package shell

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

// TestReadmeScreenshots gera os prints do README com notas de exemplo.
// Só roda com RABISCO_SCREENSHOTS=<pasta de saída>.
func TestReadmeScreenshots(t *testing.T) {
	out := os.Getenv("RABISCO_SCREENSHOTS")
	if out == "" {
		t.Skip("defina RABISCO_SCREENSHOTS para gerar os prints")
	}
	withoutAcademic(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	dir := filepath.Join(home, "Notas")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(name, text string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	ideias := write("ideias.md", `# Ideias da semana

Rabisco guarda tudo sozinho: feche o app, desligue o PC, as abas voltam.

## Para fazer

- [x] Renomear abas sem salvar
- [x] Tema escuro carbono
- [ ] Revisar o orçamento de março

## Links

Documentação: https://github.com/AlessandroMata/rabisco

> Ctrl+clique abre o link no navegador.
`)
	lista := write("compras.txt", "arroz 2kg\nfeijão 1kg\ncafé 500g\nleite 6x\npão integral\n\n# total estimado: R$ 84,90\n")

	s, tt := newTestShell(t, ideias, lista)
	s.NewDocument()
	draft := s.activeTab()
	draft.replaceText("Rascunho que nunca foi salvo.\n\nContinua aqui depois de reiniciar.\n")
	s.applyTabRename(draft.ID, "Rascunho")
	draft.Color = 2
	s.tabs[0].Color = 3

	shot := func(name string) {
		t.Helper()
		tt.Frame()
		tt.Frame()
		f, err := os.Create(filepath.Join(out, name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, tt.Image()); err != nil {
			t.Fatal(err)
		}
	}

	s.useCarbon()
	s.activate(0)
	shot("escuro-carbono")

	s.useTerminal()
	s.activate(1)
	shot("terminal-verde")

	s.prefs.ThemeMode, s.prefs.ColorThemeID = "light", ""
	s.setPref("themeMode")
	s.setPref("colorThemeId")
	s.activate(0)
	shot("claro")

	s.useCarbon()
	s.activate(0)
	s.query, s.replaceWith, s.useRegex = `\[ \]`, "[x]", true
	s.openFind(true)
	shot("localizar-regex")
}
