package shell

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/egoist/mygo"

	"nomo/desktop/internal/docfs"
)

// Nome e exportação de abas: renomear a aba (só o rótulo; o arquivo em disco não muda) e gravar o texto
// atual de uma ou de todas as abas em arquivos escolhidos, sem salvar a aba — ela continua com o mesmo
// caminho e o mesmo estado de "não salvo".

// beginRenameTab abre o diálogo de renomear para a aba t.
func (s *Shell) beginRenameTab(t *Tab) {
	s.renaming, s.renameTab, s.renameFrom, s.renameTo = true, t.ID, "", t.Name(s.untitledName)
}

// applyTabRename define o título da aba; nome vazio volta ao nome do arquivo.
func (s *Shell) applyTabRename(id int, name string) {
	if t := s.tabWithID(id); t != nil {
		t.Title = strings.TrimSpace(name)
		s.updateTitle()
	}
}

// tabFileName é o nome de arquivo usado ao exportar t (o título com extensão; .md quando não tiver).
func (s *Shell) tabFileName(t *Tab) string {
	name := strings.Map(func(r rune) rune {
		if strings.ContainsRune(`/\:*?"<>|`, r) || r < 32 {
			return '_'
		}
		return r
	}, strings.TrimSpace(t.Name(s.untitledName)))
	if name == "" {
		name = "aba"
	}
	if filepath.Ext(name) == "" {
		name += ".md"
	}
	return name
}

// tabSnapshot retorna o texto atual de t como seria gravado em disco (quebras de linha originais).
func (s *Shell) tabSnapshot(t *Tab) string {
	s.commitManuscript(t)
	t.syncFromSource()
	return t.diskText(t.text())
}

// exportTab grava o texto atual de t no arquivo escolhido, sem alterar a aba.
func (s *Shell) exportTab(t *Tab) {
	name, text, enc := s.tabFileName(t), s.tabSnapshot(t), t.Encoding
	go func() {
		path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{Parent: s.win, DefaultPath: name, Filters: s.markdownFilters(), CreateDirectories: true})
		if err != nil || path == "" {
			return
		}
		if filepath.Ext(path) == "" {
			path += filepath.Ext(name)
		}
		_, err = docfs.WriteDocument(path, text, enc)
		s.post(func() {
			if err != nil {
				s.status = s.tr("exportFailed") + ": " + err.Error()
				return
			}
			s.status = s.tr("tabExported", "path", path)
		})
	}()
}

// exportAllTabs grava o texto atual de todas as abas numa pasta escolhida. Nomes repetidos ou já existentes
// na pasta recebem um sufixo " (2)", " (3)"…; nenhum arquivo existente é sobrescrito.
func (s *Shell) exportAllTabs() {
	type item struct {
		name, text string
		enc        docfs.Encoding
	}
	items := make([]item, 0, len(s.tabs))
	for _, t := range s.tabs {
		items = append(items, item{s.tabFileName(t), s.tabSnapshot(t), t.Encoding})
	}
	if len(items) == 0 {
		return
	}
	go func() {
		dirs, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: s.win, Directory: true, Title: s.tr("exportAllTabsTitle")})
		if err != nil || len(dirs) == 0 {
			return
		}
		dir := dirs[0]
		count := 0
		var failed error
		for _, it := range items {
			path := uniquePath(dir, it.name)
			if _, err := docfs.WriteDocument(path, it.text, it.enc); err != nil {
				failed = err
				continue
			}
			count++
		}
		s.post(func() {
			if failed != nil {
				s.status = s.tr("exportFailed") + ": " + failed.Error()
				return
			}
			s.status = s.tr("tabsExported", "count", strconv.Itoa(count), "path", dir)
		})
	}()
}

// uniquePath retorna dir/name, ou dir/"name (n).ext" com o menor n cujo arquivo ainda não existe.
func uniquePath(dir, name string) string {
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)
	path := filepath.Join(dir, name)
	for n := 2; ; n++ {
		if _, err := os.Lstat(path); os.IsNotExist(err) {
			return path
		}
		path = filepath.Join(dir, fmt.Sprintf("%s (%d)%s", base, n, ext))
	}
}
