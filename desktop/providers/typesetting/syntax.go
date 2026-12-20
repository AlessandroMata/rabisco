package typesetting

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// 静态签名直接交给原生编辑器显示，接受候选时只替换已输入的名称。
type syntaxHint struct{ name, signature, doc string }

var texHints = []syntaxHint{
	{"documentclass", `\documentclass[options]{class}`, "Escolhe a classe do documento, que define o layout básico de artigo, relatório ou livro."},
	{"usepackage", `\usepackage[options]{package}`, "Carrega um pacote; as opções vão entre colchetes."},
	{"begin", `\begin{environment}`, "Inicia o ambiente indicado; faz par com o comando de fim de mesmo nome."},
	{"end", `\end{environment}`, "Encerra o ambiente indicado."},
	{"section", `\section{title}`, "Cria um título de seção, normalmente numerado automaticamente e incluído no sumário."},
	{"subsection", `\subsection{title}`, "Cria um título de subseção dentro da seção atual."},
	{"subsubsection", `\subsubsection{title}`, "Cria um título de nível seguinte dentro da subseção atual."},
	{"chapter", `\chapter{title}`, "Cria um título de capítulo em classes de documento que suportam capítulos."},
	{"label", `\label{key}`, "Define um rótulo de referência cruzada para o objeto numerado na posição atual."},
	{"ref", `\ref{key}`, "Exibe o número correspondente ao rótulo."},
	{"eqref", `\eqref{key}`, "Referencia o número de uma equação entre parênteses; requer amsmath."},
	{"cite", `\cite{key}`, "Insere uma citação pela chave bibliográfica."},
	{"caption", `\caption{text}`, "Adiciona numeração e legenda a uma figura ou tabela."},
	{"includegraphics", `\includegraphics[width=…]{file}`, "Insere uma imagem, com largura configurável; requer graphicx."},
	{"input", `\input{file}`, "Lê outro arquivo-fonte na posição atual."},
	{"include", `\include{file}`, "Carrega o arquivo como unidade independente, com quebra de página antes e depois."},
	{"textbf", `\textbf{text}`, "Compõe em negrito o texto do argumento."},
	{"emph", `\emph{text}`, "Enfatiza o texto, normalmente alternando entre romano e itálico."},
	{"frac", `\frac{numerator}{denominator}`, "Compõe uma fração; os dois argumentos são numerador e denominador."},
	{"sqrt", `\sqrt[index]{expression}`, "Compõe um radical; o índice da raiz pode ser dado entre colchetes."},
	{"mathbf", `\mathbf{symbol}`, "Usa letras romanas em negrito no modo matemático."},
	{"mathbb", `\mathbb{symbol}`, "Compõe símbolos em negrito duplo (blackboard bold); normalmente requer amsfonts."},
	{"newcommand", `\newcommand{\name}[n]{definition}`, "Define um novo comando, com número de argumentos configurável."},
	{"bibliography", `\bibliography{database}`, "Indica o banco de dados BibTeX e compõe as referências bibliográficas."},
}
var typHints = []syntaxHint{
	{"set", "#set element(arguments)", "Define os parâmetros padrão do elemento indicado no escopo atual."},
	{"show", "#show selector: transformation", "Define um seletor e uma regra de transformação para personalizar a exibição dos elementos."},
	{"let", "#let name = value", "Dá nome a um valor ou função para reutilizá-lo adiante."},
	{"import", "#import \"path\": names", "Importa as definições indicadas de um arquivo ou pacote."},
	{"include", "#include \"path\"", "Insere na posição atual o conteúdo de outro documento Typst."},
	{"text", "#text(font: …, size: …)[body]", "Define fonte, tamanho ou cor e compõe o corpo do texto."},
	{"heading", "#heading(level: …)[body]", "Cria um título do nível indicado, que pode aparecer no sumário."},
	{"figure", "#figure(body, caption: …)", "Compõe o conteúdo como figura/tabela com legenda e passível de referência."},
	{"image", "#image(path, width: …)", "Carrega uma imagem de um arquivo, com tamanho de exibição configurável."},
	{"table", "#table(columns: …, ..cells)", "Organiza os dados da tabela em colunas e compõe as células."},
	{"grid", "#grid(columns: …, ..cells)", "Dispõe o conteúdo em linhas e colunas, para layout."},
	{"page", "#page(margin: …)[body]", "Define tamanho da página, margens ou cabeçalho e rodapé."},
	{"par", "#par(justify: true)[body]", "Define propriedades do parágrafo, como alinhamento e recuo."},
	{"align", "#align(alignment)[body]", "Alinha o conteúdo na horizontal ou na vertical."},
	{"strong", "#strong[body]", "Ênfase forte, normalmente composta em negrito."},
	{"emph", "#emph[body]", "Enfatiza o conteúdo, normalmente composto em itálico."},
	{"bibliography", "#bibliography(path, style: …)", "Carrega o banco de dados bibliográfico e gera a lista de referências."},
	{"cite", "#cite(<key>)", "Insere uma citação pela chave bibliográfica."},
	{"ref", "#ref(<label>)", "Referencia um elemento marcado por rótulo ou uma obra bibliográfica."},
	{"outline", "#outline(title: …)", "Gera o sumário a partir de títulos e outros elementos."},
	{"link", "#link(dest)[body]", "Cria um link para uma URL ou posição do documento."},
	{"pagebreak", "#pagebreak()", "Começa a compor o conteúdo seguinte em uma nova página."},
}
var envHints = []syntaxHint{
	{"document", "document", "Envolve o corpo do documento."},
	{"equation", "equation", "Compõe uma única equação em destaque, numerada."},
	{"equation*", "equation*", "Compõe uma equação em destaque, sem numeração."},
	{"align", "align", "Alinha várias equações por pontos de alinhamento; numera cada linha por padrão."},
	{"align*", "align*", "Alinha várias equações por pontos de alinhamento, sem numeração."},
	{"aligned", "aligned", "Insere um grupo de equações alinhadas dentro de um ambiente matemático."},
	{"matrix", "matrix", "Compõe uma matriz sem delimitadores."},
	{"pmatrix", "pmatrix", "Compõe uma matriz entre parênteses."},
	{"bmatrix", "bmatrix", "Compõe uma matriz entre colchetes."},
	{"figure", "figure", "Cria uma figura flutuante."},
	{"table", "table", "Cria uma tabela flutuante."},
	{"tabular", "tabular", "Compõe as células da tabela conforme o formato de colunas."},
	{"itemize", "itemize", "Compõe uma lista com marcadores."},
	{"enumerate", "enumerate", "Compõe uma lista numerada automaticamente."},
	{"proof", "proof", "Compõe o texto de uma demonstração; normalmente fornecido por amsthm."},
	{"theorem", "theorem", "Compõe o texto de um teorema; o ambiente precisa ser definido antes."},
	{"abstract", "abstract", "Compõe o resumo do documento."},
	{"center", "center", "Centraliza o conteúdo do ambiente."},
}

func syntaxWord(ch byte) bool { return ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' }
func hintsAt(kind, line string) ([]syntaxHint, int) {
	at := len(line)
	for at > 0 && (syntaxWord(line[at-1]) || kind == kindTypst && strings.ContainsRune("0123456789_-", rune(line[at-1]))) {
		at--
	}
	before := line[:at]
	if kind == kindLaTeX {
		for i := 0; i < len(before); i++ {
			switch before[i] {
			case '\\':
				i++
			case '%':
				return nil, 0
			}
		}
		if strings.HasSuffix(before, `\begin{`) || strings.HasSuffix(before, `\end{`) {
			return envHints, at
		}
		n := len(before) - len(strings.TrimRight(before, `\`))
		if n%2 == 1 {
			return texHints, at
		}
	} else if kind == kindTypst {
		trim := strings.TrimRight(before, " \t")
		rule := len(trim) < len(before) && (strings.HasSuffix(trim, "#set") || strings.HasSuffix(trim, "#show"))
		if strings.HasSuffix(before, "#") || rule {
			toks, _ := typesetTokens(false, line, 0, nil)
			if len(toks) > 0 {
				switch toks[len(toks)-1].Kind {
				case editor.TokenString, editor.TokenComment, editor.TokenCode:
					return nil, 0
				}
			}
			return typHints, at
		}
	}
	return nil, 0
}

var texDeclaration = regexp.MustCompile(`^\s*\\(?:newcommand|renewcommand|providecommand|DeclareMathOperator)\*?\s*\{?\\([A-Za-z]+)\}?([[:blank:]]*\[[0-9]\])?`)
var typDeclaration = regexp.MustCompile(`^\s*#let\s+([A-Za-z][A-Za-z0-9_-]*)(\([^()]{0,100}\))?\s*=`)

// 缓存只归当前源码状态所有，最多 32 KiB 声明区、128 个名字，不持有旧快照。
type declaredHints struct {
	prefix  string
	items   []syntaxHint
	version uint64
	valid   bool
}

func (d *declaredHints) get(s editor.Snapshot, kind string) []syntaxHint {
	if d.valid && d.version == s.Version() {
		return d.items
	}
	capEnd := min(s.Len(), 32768)
	// 上一版导言区（含结束标记）完全相同时，正文编辑不再解析或复制它。
	end := capEnd
	if kind == kindLaTeX && strings.HasSuffix(d.prefix, `\begin{document}`) {
		end = min(end, len(d.prefix))
	}
	pos := 0
	equal := d.valid && end == len(d.prefix)
	if equal {
		s.Chunks(0, end, func(v string) bool { equal = d.prefix[pos:pos+len(v)] == v; pos += len(v); return equal })
	}
	d.valid, d.version = true, s.Version()
	if equal {
		return d.items
	}
	text := s.Slice(0, capEnd)
	if kind == kindLaTeX {
		if i := strings.Index(text, `\begin{document}`); i >= 0 {
			text = text[:i+len(`\begin{document}`)]
		}
	}
	d.prefix = strings.Clone(text)
	d.items = nil
	re := typDeclaration
	if kind == kindLaTeX {
		re = texDeclaration
	}
	for l := range strings.Lines(d.prefix) {
		m := re.FindStringSubmatch(l)
		if m == nil || len(m[1]) > 80 {
			continue
		}
		d.items = append(d.items, syntaxHint{m[1], strings.TrimSpace(m[0]), "Declarado no arquivo atual; a assinatura da definição aparece à direita."})
		if len(d.items) == 128 {
			break
		}
	}
	return d.items
}

func bindTypesetHints(st *editor.State, kind string) func() {
	var declarations declaredHints
	st.OnCompletion = func(req editor.CompletionRequest) {
		snap := st.Buffer.Snapshot()
		if req.Version != snap.Version() || req.Offset < 0 || req.Offset > snap.Len() {
			return
		}
		begin := snap.LineStart(snap.LineOf(req.Offset))
		if req.Offset-begin > 2048 {
			return
		}
		line := snap.Slice(begin, req.Offset)
		catalog, at := hintsAt(kind, line)
		if catalog == nil {
			return
		}
		var items []editor.Completion
		add := func(h syntaxHint) {
			if strings.HasPrefix(h.name, line[at:]) {
				items = append(items, editor.Completion{Label: h.name, Insert: h.name, Detail: h.signature, Documentation: h.doc, Kind: editor.CompletionFunction})
			}
		}
		for _, h := range catalog {
			add(h)
		}
		if at > 0 && (line[at-1] == '\\' || line[at-1] == '#') {
			for _, h := range declarations.get(snap, kind) {
				add(h)
			}
		}
		st.ShowCompletions(begin+at, items)
	}
	// MyGo 自动补全只识别单词和少数标点。保留原生输入与撤销，在字符提交后的下一帧请求候选。
	trigger := "#"
	if kind == kindLaTeX {
		trigger = "\\"
	}
	pending := false
	st.OnInput = func(ev ui.InputEvent) bool {
		if ev.Kind == ui.InputText {
			pending = ev.Text == trigger
		}
		return false
	}
	return func() {
		if !pending {
			return
		}
		pending = false
		at := st.Cursor()
		if st.Focused() && at > 0 && st.Buffer.Snapshot().Slice(at-1, at) == trigger {
			st.Run(editor.ShowCompletions)
		}
	}
}

var texLanguage = typesetLanguage(true)
var typLanguage = typesetLanguage(false)

func typesetLanguage(tex bool) *editor.Language {
	name, comment := "Typst", "//"
	imports := regexp.MustCompile(`^\s*#(?:import|include)\b`)
	if tex {
		name, comment = "LaTeX", "%"
		imports = regexp.MustCompile(`^\s*\\(?:usepackage|RequirePackage)\b`)
	}
	pairs := []editor.BracketPair{{Open: "{", Close: "}"}, {Open: "[", Close: "]"}, {Open: "(", Close: ")"}}
	return &editor.Language{Name: name, Imports: imports, LineComment: comment, Brackets: pairs, AutoClose: pairs, Tokenizer: editor.TokenizerFunc(func(l string, s uint64, t []editor.Token) ([]editor.Token, uint64) {
		return typesetTokens(tex, l, s, t)
	})}
}

// Typst 块注释可以嵌套；跨行状态由编辑器的增量高亮器保存。
func typesetTokens(tex bool, line string, state uint64, tokens []editor.Token) ([]editor.Token, uint64) {
	emit := func(end int, k editor.TokenKind) {
		if n := len(tokens); n > 0 && tokens[n-1].Kind == k {
			tokens[n-1].End = end
		} else {
			tokens = append(tokens, editor.Token{End: end, Kind: k})
		}
	}
	for i := 0; i < len(line); {
		k := editor.TokenText
		switch {
		case !tex && (state > 0 || strings.HasPrefix(line[i:], "/*")):
			if state == 0 {
				state++
				i += 2
			}
			for i < len(line) && state > 0 {
				switch {
				case strings.HasPrefix(line[i:], "/*"):
					state++
					i += 2
				case strings.HasPrefix(line[i:], "*/"):
					state--
					i += 2
				default:
					i++
				}
			}
			k = editor.TokenComment
		case tex && line[i] == '%' || !tex && strings.HasPrefix(line[i:], "//"):
			i = len(line)
			k = editor.TokenComment
		case !tex && (line[i] == '"' || line[i] == '`'):
			quote := line[i]
			i++
			for i < len(line) {
				ch := line[i]
				i++
				if ch == quote {
					break
				}
				if ch == '\\' && i < len(line) {
					i++
				}
			}
			k = editor.TokenString
		case tex && line[i] == '\\':
			i++
			a := i
			for i < len(line) && (syntaxWord(line[i]) || line[i] == '@') {
				i++
			}
			if a == i && i < len(line) {
				_, n := utf8.DecodeRuneInString(line[i:])
				i += n
			}
			k = editor.TokenFunction
		case !tex && line[i] == '#':
			i++
			for i < len(line) {
				r, size := utf8.DecodeRuneInString(line[i:])
				if !(unicode.IsLetter(r) || unicode.IsMark(r) || unicode.IsDigit(r) || r == '_' || r == '-') {
					if r == '.' && i+1 < len(line) {
						next, _ := utf8.DecodeRuneInString(line[i+1:])
						if unicode.IsLetter(next) || next == '_' {
							i++
							continue
						}
					}
					break
				}
				i += size
			}
			k = editor.TokenFunction
		case !tex && line[i] == '\\' && i+1 < len(line):
			_, size := utf8.DecodeRuneInString(line[i+1:])
			i += 1 + size
			k = editor.TokenEscape
		case strings.IndexByte("{}[]()$", line[i]) >= 0:
			i++
			k = editor.TokenPunctuation
		default:
			i++
		}
		emit(i, k)
	}
	return tokens, state
}
