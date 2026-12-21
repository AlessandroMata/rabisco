package shell

import (
	"github.com/egoist/mygo/ui"
	"nomo/desktop/ui/themes"
	"os"
	"path/filepath"
	"testing"

	"nomo/desktop/internal/config"
	"nomo/desktop/internal/docfs"
	"nomo/desktop/internal/i18n"
)

// TestRegexFindAndReplaceInAllTabs: busca com regex (grupos no substituto) e substituição em todas as abas.
func TestRegexFindAndReplaceInAllTabs(t *testing.T) {
	re, err := findRegexp(`(\d+)-(\d+)`, true, true, false)
	if err != nil {
		t.Fatal(err)
	}
	if got := regexMatches(re, "a 1-2 b 30-40"); len(got) != 2 || got[1] != [2]int{8, 13} {
		t.Fatalf("matches = %v", got)
	}
	lit, _ := findRegexp("a.b", false, false, false)
	if got := regexMatches(lit, "A.B axb"); len(got) != 1 {
		t.Fatalf("literal = %v", got)
	}
	s, _ := newTestShell(t, writeDoc(t, "x 1-2\n"), writeDoc(t, "nada\n"), writeDoc(t, "3-4 e 5-6\n"))
	s.query, s.replaceWith, s.useRegex = `(\d+)-(\d+)`, "$2-$1", true
	s.replaceInAllTabs()
	if s.tabs[0].text() != "x 2-1\n" || s.tabs[2].text() != "4-3 e 6-5\n" || s.tabs[1].Dirty() {
		t.Fatalf("textos: %q %q", s.tabs[0].text(), s.tabs[2].text())
	}
	if s.status != "3 substituições em 2 abas" {
		t.Fatalf("status = %q", s.status)
	}
}

// TestEOLConversionMarksDirty: converter o fim de linha marca a aba como alterada e vale no disco.
func TestEOLConversionMarksDirty(t *testing.T) {
	tab := newTab(1, "", "a\nb\n", docfs.EncodingUTF8)
	tab.setEOL("\r\n")
	if !tab.Dirty() || tab.diskText(tab.text()) != "a\r\nb\r\n" || eolLabel(tab.eol) != "Windows (CR LF)" {
		t.Fatalf("dirty=%v disk=%q", tab.Dirty(), tab.diskText(tab.text()))
	}
	tab.markSaved(tab.text())
	if tab.Dirty() {
		t.Fatal("continua alterada após salvar")
	}
	tab.setEncoding(docfs.EncodingANSI)
	if !tab.Dirty() || encodingLabel(tab.Encoding) != "ANSI" {
		t.Fatal("converter codificação não marcou alteração")
	}
}

// TestNotesModeDisablesAcademic: sem o modo acadêmico, .tex abre como texto (sem prévia/Scholar) e o menu não
// tem o espaço acadêmico nem exportação PDF/Word.
func TestNotesModeDisablesAcademic(t *testing.T) {
	withoutAcademic(t)
	if isManuscript(&Tab{Path: "/x/paper.tex"}) {
		t.Fatal(".tex tratado como manuscrito")
	}
	s, _ := newTestShell(t)
	for _, g := range s.menuGroups() {
		if g.label == "scholarWorkspace" {
			t.Fatal("menu acadêmico visível")
		}
		for _, it := range g.items {
			if it.id == "exportPdf" || it.id == "exportWord" {
				t.Fatalf("item %s visível", it.id)
			}
		}
	}
}

// TestSessionRestoredWithFileArgument: como no Notepad++, a sessão anterior volta mesmo abrindo com um arquivo.
func TestSessionRestoredWithFileArgument(t *testing.T) {
	cfg, _ := config.Load(filepath.Join(t.TempDir(), config.FileName))
	a, b := writeDoc(t, "a\n"), writeDoc(t, "b\n")
	s := New(Options{Config: cfg, Locale: i18n.PtBR, Primary: true, Files: []string{a}})
	s.persistWorkspace(false)
	r := New(Options{Config: cfg, Locale: i18n.PtBR, Primary: true, Files: []string{b}})
	if len(r.tabs) != 2 || r.tabs[0].Path != a || r.tabs[1].Path != b {
		t.Fatalf("abas: %d", len(r.tabs))
	}
}

// TestLineNumbersAndWrapPrefs: as preferências valem para editores de texto novos e abertos.
func TestLineNumbersAndWrapPrefs(t *testing.T) {
	p := filepath.Join(t.TempDir(), "n.txt")
	_ = os.WriteFile(p, []byte("linha\n"), 0o644)
	s, _ := newTestShell(t, p)
	defer func() { sourceWrap, sourceLineNumbers = true, true }()
	s.toggleWordWrap()
	s.toggleLineNumbers()
	src := s.tabs[0].source
	if src == nil || src.SoftWrap || src.LineNumbers != lineNumbersMode() || sourceLineNumbers {
		t.Fatalf("source=%v", src)
	}
}

// TestSidebarCloseButton: o X do cabeçalho da barra lateral a fecha (preferência sidebarHidden).
func TestSidebarCloseButton(t *testing.T) {
	s, tt := newTestShell(t, writeDoc(t, "a\n"))
	s.prefs.SidebarHidden = false
	tt.Frame()
	if err := tt.Click(s.tr("closeSidebar")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !s.prefs.SidebarHidden {
		t.Fatal("barra lateral continua aberta")
	}
}

// TestOutlineCloseAndViewToggles: o X fecha a estrutura do documento; o menu Exibir mostra o estado das opções.
func TestOutlineCloseAndViewToggles(t *testing.T) {
	s, tt := newTestShell(t, writeDoc(t, "# A\n\n## B\n"))
	s.prefs.OutlineVisible = true
	tt.Frame()
	if err := tt.Click(s.tr("hideOutline")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if s.prefs.OutlineVisible {
		t.Fatal("estrutura continua aberta")
	}
	if on, ok := s.viewToggle("outline"); !ok || on {
		t.Fatalf("viewToggle outline = %v %v", on, ok)
	}
	s.runCommand(command{id: "outline", run: func(s *Shell) { s.toggleOutline() }})
	if on, _ := s.viewToggle("outline"); !on {
		t.Fatal("comando não reabriu a estrutura")
	}
}

// TestThemeDefaultsCarbonAndCustomColors: abre seguindo o tema do sistema; "Escuro carbono" liga escuro + Carbono
// (cinza, não preto) também na janela; cor do texto/fundo personalizada vale no documento e no editor de texto.
func TestThemeDefaultsCarbonAndCustomColors(t *testing.T) {
	if d := defaultPrefs(); d.ThemeMode != "system" {
		t.Fatalf("tema padrão = %q", d.ThemeMode)
	}
	p := filepath.Join(t.TempDir(), "n.txt")
	_ = os.WriteFile(p, []byte("x\n"), 0o644)
	s, tt := newTestShell(t, p)
	s.useCarbon()
	tt.Frame()
	if s.prefs.ThemeMode != "dark" || s.currentTheme().ID != themes.CarbonThemeID {
		t.Fatal("Carbono não ligado")
	}
	if bg := s.ch.content; bg != ui.Hex("#33363B") || s.ch.sidebar != ui.Hex("#2E3135") {
		t.Fatalf("janela não está em carbono: content=%v sidebar=%v", bg, s.ch.sidebar)
	}
	s.prefs.CustomTextColor, s.prefs.CustomBackgroundColor = "#FFCC00", "#102030"
	tt.Frame()
	if s.docFg != ui.Hex("#FFCC00") || s.docBg != ui.Hex("#102030") {
		t.Fatalf("cores personalizadas: fg=%v bg=%v", s.docFg, s.docBg)
	}
	if st := s.tabs[0].Source(); st.Theme == nil || st.Theme.Text != ui.Hex("#FFCC00") {
		t.Fatal("editor de texto sem a cor personalizada")
	}
}

// TestURLAtFindsBareLinks: URL solta sob o cursor (com www. virando https e sem pontuação final).
func TestURLAtFindsBareLinks(t *testing.T) {
	text := "veja https://exemplo.com/a?b=1. e www.site.com.br, fim\nmailto:x@y.z"
	cases := map[int]string{6: "https://exemplo.com/a?b=1", 40: "https://www.site.com.br", 2: "", len(text) - 2: "mailto:x@y.z"}
	for off, want := range cases {
		if got := urlAt(text, off); got != want {
			t.Errorf("urlAt(%d) = %q, want %q", off, got, want)
		}
	}
}

// TestNewTabButtonAndCloseAsksToSave: botão "Nova aba" cria aba; fechar aba com alteração pergunta antes.
func TestNewTabButtonAndCloseAsksToSave(t *testing.T) {
	s, tt := newTestShell(t, writeDoc(t, "a\n"))
	if err := tt.Click(s.tr("newTab")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(s.tabs) != 2 {
		t.Fatalf("abas = %d", len(s.tabs))
	}
	s.tabs[0].Ed.SetSource("alterado\n")
	s.requestClose([]int{s.tabs[0].ID}, false)
	if !s.confirmOpen || len(s.tabs) != 2 {
		t.Fatal("fechar aba alterada não perguntou se quer salvar")
	}
}

// TestTerminalGreenTheme: "Terminal verde" deixa o texto verde sobre fundo escuro, também na janela.
func TestTerminalGreenTheme(t *testing.T) {
	s, tt := newTestShell(t, writeDoc(t, "a\n"))
	s.useTerminal()
	tt.Frame()
	if s.docFg != ui.Hex("#33FF66") || s.docBg != ui.Hex("#121412") || s.ch.sidebar != ui.Hex("#161916") {
		t.Fatalf("fg=%v bg=%v sidebar=%v", s.docFg, s.docBg, s.ch.sidebar)
	}
}
