package shell

import (
	"os"
	"regexp"
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"nomo/desktop/internal/docfs"
	"nomo/desktop/internal/textcodec"
)

// Opções no estilo do Notepad++: quebra de linha e números de linha no editor de texto, codificação e fim de
// linha na barra de status, busca com expressão regular e substituição em todas as abas.

// sourceWrap e sourceLineNumbers valem para todos os editores de texto (prefs notepadWordWrap /
// notepadLineNumbers); applyNotepadView os atualiza e aplica às abas abertas.
var (
	sourceWrap        = true
	sourceLineNumbers = true
)

func (s *Shell) applyNotepadView() {
	sourceWrap, sourceLineNumbers = s.prefs.NotepadWordWrap, s.prefs.NotepadLineNumbers
	for _, sh := range append(registry.shells, s) {
		for _, t := range sh.tabs {
			if t.source != nil {
				t.source.SoftWrap = sourceWrap
				t.source.LineNumbers = lineNumbersMode()
			}
		}
	}
}

func lineNumbersMode() editor.LineNumbers {
	if sourceLineNumbers {
		return editor.LineNumbersOn
	}
	return editor.LineNumbersOff
}

func (s *Shell) toggleWordWrap() {
	s.prefs.NotepadWordWrap = !s.prefs.NotepadWordWrap
	s.setPref("notepadWordWrap")
	s.applyNotepadView()
}

func (s *Shell) toggleLineNumbers() {
	s.prefs.NotepadLineNumbers = !s.prefs.NotepadLineNumbers
	s.setPref("notepadLineNumbers")
	s.applyNotepadView()
}

// --- Fim de linha e codificação -------------------------------------------------------------------------

var eolChoices = []struct{ eol, label string }{
	{"\r\n", "Windows (CR LF)"}, {"\n", "Unix (LF)"}, {"\r", "Macintosh (CR)"},
}

var encodingChoices = []struct {
	enc   docfs.Encoding
	label string
}{
	{docfs.EncodingUTF8, "UTF-8"}, {docfs.EncodingUTF8BOM, "UTF-8 com BOM"}, {docfs.EncodingANSI, "ANSI"},
	{docfs.EncodingUTF16LEBOM, "UTF-16 LE BOM"}, {docfs.EncodingUTF16BEBOM, "UTF-16 BE BOM"}, {docfs.EncodingGBK, "GBK"},
}

func eolLabel(eol string) string {
	for _, c := range eolChoices {
		if c.eol == eol {
			return c.label
		}
	}
	return "Unix (LF)"
}

func encodingLabel(enc docfs.Encoding) string {
	for _, c := range encodingChoices {
		if c.enc == enc {
			return c.label
		}
	}
	if enc == "" {
		return "UTF-8"
	}
	return string(enc)
}

// setEOL converte o fim de linha da aba (vale no próximo salvamento) e marca a aba como alterada.
func (t *Tab) setEOL(eol string) {
	if t.eol == eol && t.mixedRaw == "" {
		return
	}
	t.eol, t.mixedRaw, t.metaDirty = eol, "", true
}

// setEncoding troca a codificação usada ao salvar ("Converter para…") e marca a aba como alterada.
func (t *Tab) setEncoding(enc docfs.Encoding) {
	if t.Encoding != enc {
		t.Encoding, t.metaDirty = enc, true
	}
}

// reopenWithEncoding relê o arquivo da aba interpretando os bytes na codificação escolhida ("Codificar em…").
func (s *Shell) reopenWithEncoding(t *Tab, enc docfs.Encoding) {
	if t.Path == "" || t.Dirty() {
		return
	}
	data, err := os.ReadFile(t.Path)
	if err != nil {
		s.status = err.Error()
		return
	}
	text, err := textcodec.Decoding(data, enc)
	if err != nil {
		s.status = err.Error()
		return
	}
	text = t.adoptLineEndings(text)
	t.replaceText(text)
	t.markSaved(text)
	t.Encoding = enc
}

// notepadStatus mostra fim de linha e codificação na barra de status; clicar abre o menu de conversão.
func (s *Shell) notepadStatus(c *ui.Context, tab *Tab) {
	item := func(key, text string, menu func(m *ui.Menu)) {
		b := ui.ButtonBase(c.Key(key)).Padding(1, 6).Radius(c.Theme().Radius).Shrink(0)
		if b.Hovered() {
			b.Background(s.ch.hover)
		}
		b.Children(func() { ui.Text(c.Key(key), text).FontSize(11).TextColor(s.ch.muted).SingleLine() })
		b.Menu(menu)
	}
	item("eol", eolLabel(tab.eol), func(m *ui.Menu) {
		for _, ch := range eolChoices {
			if m.Item(s.tr("convertEOLTo", "eol", ch.label)).Disabled(ch.eol == tab.eol && tab.mixedRaw == "").Chosen() {
				tab.setEOL(ch.eol)
			}
		}
	})
	item("enc", encodingLabel(tab.Encoding), func(m *ui.Menu) {
		m.Submenu(s.tr("encodeIn"), func(sub *ui.Menu) {
			for _, ch := range encodingChoices[:3] {
				if sub.Item(ch.label).Disabled(tab.Path == "" || tab.Dirty()).Chosen() {
					s.reopenWithEncoding(tab, ch.enc)
				}
			}
		})
		m.Submenu(s.tr("convertTo"), func(sub *ui.Menu) {
			for _, ch := range encodingChoices {
				if sub.Item(ch.label).Disabled(ch.enc == tab.Encoding).Chosen() {
					tab.setEncoding(ch.enc)
				}
			}
		})
	})
}

// --- Busca com expressão regular e substituição em todas as abas ---------------------------------------

// findRegexp compila a busca: expressão regular quando useRegex, senão o texto literal; matchCase e wholeWord como
// na busca normal.
func findRegexp(query string, useRegex, matchCase, wholeWord bool) (*regexp.Regexp, error) {
	pat := query
	if !useRegex {
		pat = regexp.QuoteMeta(query)
	}
	if wholeWord {
		pat = `\b(?:` + pat + `)\b`
	}
	if !matchCase {
		pat = `(?i)` + pat
	}
	return regexp.Compile(`(?m)` + pat)
}

// regexMatches retorna os intervalos (bytes) das ocorrências não vazias de re em text.
func regexMatches(re *regexp.Regexp, text string) [][2]int {
	var out [][2]int
	for _, m := range re.FindAllStringIndex(text, -1) {
		if m[1] > m[0] {
			out = append(out, [2]int{m[0], m[1]})
		}
	}
	return out
}

// replaceInAllTabs substitui as ocorrências da busca atual em todas as abas da janela (cada uma continua com
// desfazer) e informa quantas substituições houve.
func (s *Shell) replaceInAllTabs() {
	re, err := findRegexp(s.query, s.useRegex, s.matchCase, s.wholeWord)
	if err != nil || s.query == "" {
		return
	}
	total, tabs := 0, 0
	for _, t := range s.tabs {
		t.syncFromSource()
		text := t.text()
		n := len(regexMatches(re, text))
		if n == 0 {
			continue
		}
		repl := s.replaceWith
		var out string
		if s.useRegex {
			out = re.ReplaceAllString(text, repl)
		} else {
			out = re.ReplaceAllLiteralString(text, repl)
		}
		if out != text {
			t.replaceText(out)
			total += n
			tabs++
		}
	}
	s.status = s.tr("replacedInTabs", "count", strconv.Itoa(total), "tabs", strconv.Itoa(tabs))
}
