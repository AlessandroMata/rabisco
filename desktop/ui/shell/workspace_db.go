package shell

import (
	"os"
	"path/filepath"

	"github.com/ncruces/go-sqlite3"
)

// Banco SQLite do espaço de trabalho (workspace.db no diretório de dados): janelas, abas (caminho, título dado
// pelo usuário, abas combinadas) e o texto não salvo de cada aba. Substitui a configuração nativeWorkspace e os
// arquivos drafts/*.md, que só são lidos uma vez para migrar quando o banco ainda não foi gravado.
//
// Todo acesso acontece sob workspaceWrites; a conexão de cada diretório fica aberta até o fim do processo.

const workspaceDBName = "workspace.db"

const workspaceSchema = `
CREATE TABLE IF NOT EXISTS meta (key TEXT PRIMARY KEY, value TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS windows (
	idx    INTEGER PRIMARY KEY,
	folder TEXT    NOT NULL DEFAULT '',
	active INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS tabs (
	win      INTEGER NOT NULL,
	pos      INTEGER NOT NULL,
	path     TEXT    NOT NULL DEFAULT '',
	untitled INTEGER NOT NULL DEFAULT 0,
	title    TEXT    NOT NULL DEFAULT '',
	draft    TEXT    NOT NULL DEFAULT '',
	base     INTEGER NOT NULL DEFAULT 0,
	pair     INTEGER NOT NULL DEFAULT 0,
	pct      REAL    NOT NULL DEFAULT 0,
	color    INTEGER NOT NULL DEFAULT 0,
	PRIMARY KEY (win, pos)
);
CREATE TABLE IF NOT EXISTS drafts (id TEXT PRIMARY KEY, text TEXT NOT NULL);
`

var workspaceConns = map[string]*sqlite3.Conn{}

// workspaceConn retorna a conexão do banco em dataDir, criando o arquivo e o esquema na primeira vez.
// Chamar com workspaceWrites travado.
func workspaceConn(dataDir string) (*sqlite3.Conn, error) {
	if c := workspaceConns[dataDir]; c != nil {
		return c, nil
	}
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return nil, err
	}
	c, err := sqlite3.Open(filepath.Join(dataDir, workspaceDBName))
	if err != nil {
		return nil, err
	}
	// synchronous=FULL: cada gravação confirmada já está no disco (fsync), então nem uma queda de energia
	// perde o que foi gravado. O WAL mantém o banco íntegro se o processo morrer no meio de uma gravação.
	if err := c.Exec("PRAGMA journal_mode=WAL; PRAGMA synchronous=FULL; PRAGMA busy_timeout=5000;" + workspaceSchema); err != nil {
		c.Close()
		return nil, err
	}
	_ = c.Exec(`ALTER TABLE tabs ADD COLUMN color INTEGER NOT NULL DEFAULT 0`) // bancos criados antes da cor; erro = já existe
	workspaceConns[dataDir] = c
	return c, nil
}

// saveWorkspaceDB grava as janelas numa transação: insere os rascunhos novos (drafts: id → texto), troca janelas e
// abas e apaga os rascunhos que nenhuma aba referencia mais.
func saveWorkspaceDB(dataDir string, windows []workspaceWindow, drafts map[string]string) (err error) {
	c, err := workspaceConn(dataDir)
	if err != nil {
		return err
	}
	tx, err := c.BeginImmediate()
	if err != nil {
		return err
	}
	defer tx.End(&err)

	if err = execStmt(c, `INSERT OR IGNORE INTO drafts (id, text) VALUES (?, ?)`, func(st *sqlite3.Stmt) error {
		for id, text := range drafts {
			if err := bindExec(st, id, text); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return err
	}
	if err = c.Exec(`DELETE FROM windows; DELETE FROM tabs;`); err != nil {
		return err
	}
	if err = execStmt(c, `INSERT INTO windows (idx, folder, active) VALUES (?, ?, ?)`, func(st *sqlite3.Stmt) error {
		for i, w := range windows {
			if err := bindExec(st, int64(i), w.Folder, int64(w.Active)); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return err
	}
	if err = execStmt(c, `INSERT INTO tabs (win, pos, path, untitled, title, draft, base, pair, pct, color) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, func(st *sqlite3.Stmt) error {
		for i, w := range windows {
			for j, t := range w.Tabs {
				if err := bindExec(st, int64(i), int64(j), t.Path, int64(t.Untitled), t.Title, t.Draft, t.Base, int64(t.Pair), float64(t.Pct), int64(t.Color)); err != nil {
					return err
				}
			}
		}
		return nil
	}); err != nil {
		return err
	}
	return c.Exec(`DELETE FROM drafts WHERE id NOT IN (SELECT draft FROM tabs WHERE draft <> '');
		INSERT OR REPLACE INTO meta (key, value) VALUES ('saved', '1');`)
}

// loadWorkspaceDB lê as janelas e o texto dos rascunhos referenciados. saved é false quando o banco ainda não foi
// gravado (primeira execução com esta versão): o chamador então migra o formato antigo.
func loadWorkspaceDB(dataDir string) (windows []workspaceWindow, drafts map[string]string, saved bool, err error) {
	c, err := workspaceConn(dataDir)
	if err != nil {
		return nil, nil, false, err
	}
	err = queryRows(c, `SELECT 1 FROM meta WHERE key = 'saved'`, func(*sqlite3.Stmt) { saved = true })
	if err != nil || !saved {
		return nil, nil, saved, err
	}
	if err = queryRows(c, `SELECT folder, active FROM windows ORDER BY idx`, func(st *sqlite3.Stmt) {
		windows = append(windows, workspaceWindow{Folder: st.ColumnText(0), Active: int(st.ColumnInt64(1))})
	}); err != nil {
		return nil, nil, true, err
	}
	if err = queryRows(c, `SELECT win, path, untitled, title, draft, base, pair, pct, color FROM tabs ORDER BY win, pos`, func(st *sqlite3.Stmt) {
		w := int(st.ColumnInt64(0))
		if w < 0 || w >= len(windows) {
			return
		}
		windows[w].Tabs = append(windows[w].Tabs, workspaceTab{Path: st.ColumnText(1), Untitled: int(st.ColumnInt64(2)),
			Title: st.ColumnText(3), Draft: st.ColumnText(4), Base: st.ColumnInt64(5), Pair: int(st.ColumnInt64(6)),
			Pct: float32(st.ColumnFloat(7)), Color: int(st.ColumnInt64(8))})
	}); err != nil {
		return nil, nil, true, err
	}
	drafts = map[string]string{}
	err = queryRows(c, `SELECT id, text FROM drafts`, func(st *sqlite3.Stmt) { drafts[st.ColumnText(0)] = st.ColumnText(1) })
	return windows, drafts, true, err
}

func execStmt(c *sqlite3.Conn, sql string, run func(*sqlite3.Stmt) error) error {
	st, _, err := c.Prepare(sql)
	if err != nil {
		return err
	}
	defer st.Close()
	return run(st)
}

// bindExec vincula args (string, int64 ou float64) na ordem e executa st uma vez.
func bindExec(st *sqlite3.Stmt, args ...any) error {
	for i, a := range args {
		var err error
		switch v := a.(type) {
		case string:
			err = st.BindText(i+1, v)
		case int64:
			err = st.BindInt64(i+1, v)
		case float64:
			err = st.BindFloat(i+1, v)
		}
		if err != nil {
			return err
		}
	}
	err := st.Exec()
	if rerr := st.Reset(); err == nil {
		err = rerr
	}
	return err
}

func queryRows(c *sqlite3.Conn, sql string, row func(*sqlite3.Stmt)) error {
	st, _, err := c.Prepare(sql)
	if err != nil {
		return err
	}
	defer st.Close()
	for st.Step() {
		row(st)
	}
	return st.Err()
}
