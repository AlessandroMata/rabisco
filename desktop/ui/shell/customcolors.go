package shell

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"nomo/desktop/ui/themes"
)

// Cores personalizadas do documento (cor do texto e do fundo, por cima do tema) e o acabamento do tema Carbono,
// que também pinta a janela (barra lateral, título, abas) em cinza-grafite em vez do escuro da plataforma.

// documentColors retorna fundo e texto do documento: os do tema, trocados pelas cores personalizadas válidas.
func (s *Shell) documentColors(t *themes.Theme, dark bool) (bg, fg ui.Color) {
	tok := t.Tokens(dark)
	bg, fg = tok("documentBackground"), tok("foreground")
	if c, ok := themes.Color(s.prefs.CustomBackgroundColor); ok && s.prefs.CustomBackgroundColor != "" {
		bg = c
	}
	if c, ok := themes.Color(s.prefs.CustomTextColor); ok && s.prefs.CustomTextColor != "" {
		fg = c
	}
	return bg, fg
}

// carbonChrome aplica as cores do Carbono ao tema dos controles e ao acabamento da janela (modo escuro).
func (s *Shell) carbonChrome(theme *ui.Theme, dark bool) bool {
	t := s.currentTheme()
	if !dark || !darkChromeTheme(t) {
		return false
	}
	tok := t.Tokens(true)
	theme.Background, theme.Surface, theme.SurfaceHover = tok("background"), tok("surface"), tok("hoverBackground")
	theme.Text, theme.TextMuted, theme.Border = tok("foreground"), tok("mutedForeground"), tok("border")
	return true
}

func (s *Shell) carbonWindow(dark bool) {
	t := s.currentTheme()
	if !dark || !darkChromeTheme(t) {
		return
	}
	tok := t.Tokens(true)
	s.ch.sidebar, s.ch.titlebar, s.ch.tabBar = tok("rail"), tok("chrome"), tok("rail")
	s.ch.tabActive, s.ch.separator = tok("documentBackground"), tok("border")
	s.ch.text, s.ch.muted = tok("foreground"), tok("mutedForeground")
}

// sourceTheme colore o editor de texto/código com as mesmas cores do documento.
func (s *Shell) sourceTheme(st *editor.State) {
	if st.Theme == nil || st.Theme.Background != s.docBg || st.Theme.Text != s.docFg {
		st.Theme = &editor.Theme{Background: s.docBg, Text: s.docFg}
	}
}

// darkChromeTheme informa se o tema também pinta a janela no escuro (Carbono e Terminal verde).
func darkChromeTheme(t *themes.Theme) bool {
	return t.ID == themes.CarbonThemeID || t.ID == themes.TerminalThemeID
}

// useTerminal liga o modo escuro com letras verdes estilo terminal.
func (s *Shell) useTerminal() {
	s.prefs.ThemeMode, s.prefs.ColorThemeID = "dark", themes.TerminalThemeID
	s.setPref("themeMode")
	s.setPref("colorThemeId")
}

// useCarbon liga o modo escuro com o tema Carbono (atalho do menu de tema).
func (s *Shell) useCarbon() {
	s.prefs.ThemeMode, s.prefs.ColorThemeID = "dark", themes.CarbonThemeID
	s.setPref("themeMode")
	s.setPref("colorThemeId")
}

func colorHex(c ui.Color) string { return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B) }

// colorSetting é uma linha das configurações com seletor de cor e botão para voltar à cor do tema.
func (sw *settingsWindow) colorSetting(c *ui.Context, label, key string, v *string, fallback ui.Color) {
	s := sw.s
	sw.setting(c.Key(label), s.tr(label), sw.description(label), func() ui.Element {
		row := ui.Row(c.Key(label)).Gap(8).AlignItems(ui.Center)
		row.Children(func() {
			cur := fallback
			if col, ok := themes.Color(*v); ok && *v != "" {
				cur = col
			}
			if ui.ColorWell(c.Key(label+"-well"), &cur).Label(s.tr(label)).Changed() {
				*v = colorHex(cur)
				s.setPref(key)
			}
			if ui.Button(c.Key(label+"-reset"), s.tr("useThemeColor")).Disabled(*v == "").Clicked() {
				*v = ""
				s.setPref(key)
			}
		})
		return row
	})
}
