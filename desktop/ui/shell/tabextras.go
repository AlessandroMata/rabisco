package shell

import (
	"github.com/egoist/mygo/ui"

	"nomo/desktop/ui/themes"
)

// Extras da barra de abas e de aparência: cor por aba (como "Aplicar cor à aba" do Notepad++), lista de todas as
// abas (útil quando a barra rola) e menu rápido de tema/esquema de cores.

// tabColors são as cores que se pode aplicar a uma aba (índice = Tab.Color; 0 = sem cor).
var tabColors = []struct {
	key   string
	color ui.Color
}{
	{"tabColorNone", ui.Transparent},
	{"tabColorYellow", ui.RGB(0xE8, 0xB9, 0x1E)},
	{"tabColorGreen", ui.RGB(0x3B, 0xA5, 0x5C)},
	{"tabColorBlue", ui.RGB(0x3A, 0x7B, 0xD5)},
	{"tabColorOrange", ui.RGB(0xE8, 0x7A, 0x2E)},
	{"tabColorPink", ui.RGB(0xD9, 0x4C, 0x9A)},
}

// tabColorMenu é o submenu "Cor da aba".
func (s *Shell) tabColorMenu(m *ui.Menu, tab *Tab) {
	m.Submenu(s.tr("tabColor"), func(sub *ui.Menu) {
		for i, c := range tabColors {
			it := sub.Item(s.tr(c.key)).Radio(tab.Color == i)
			if i > 0 {
				it.IconColor(c.color)
			}
			if it.Chosen() {
				tab.Color = i
			}
		}
	})
}

// tabColorMark desenha a faixa colorida de uma aba com cor.
func (s *Shell) tabColorMark(c *ui.Context, tab *Tab) {
	if tab.Color > 0 && tab.Color < len(tabColors) {
		ui.Box(c.Key("color")).Width(4).Height(14).Radius(2).Background(tabColors[tab.Color].color).Shrink(0)
	}
}

// tabListButton abre a lista de todas as abas da janela; escolher uma ativa e rola a barra até ela.
func (s *Shell) tabListButton(c *ui.Context) {
	if len(s.tabs) < 2 {
		return
	}
	s.toolButton(c.Key("tab-list"), "chevron-down", s.tr("tabList"), false).Menu(func(m *ui.Menu) {
		active := s.activeTab()
		for _, t := range s.barTabs() {
			name := t.Name(s.untitledName)
			if t.Dirty() {
				name = "● " + name
			}
			it := m.Item(name).Radio(t == active)
			if t.Color > 0 {
				it.IconColor(tabColors[t.Color].color)
			}
			if it.Chosen() {
				if i := s.findTabIndex(t.ID); i >= 0 {
					s.activate(i)
				}
			}
		}
	})
}

// newTabButton é o botão "+ Nova aba" no fim da barra de abas.
func (s *Shell) newTabButton(c *ui.Context) {
	b := ui.ButtonBase(c.Key("new-tab")).Padding(3, 8).Gap(4).Radius(c.Theme().Radius).AlignItems(ui.Center).
		Tooltip(s.tr("newTab") + " (" + s.shortcutText("new") + ")").Label(s.tr("newTab")).Shrink(0)
	if b.Hovered() {
		b.Background(s.ch.hover)
	}
	b.Children(func() {
		ui.Icon(c.Key("new-tab-icon"), s.icon("plus")).FontSize(14).TextColor(s.ch.muted)
		ui.Text(c.Key("new-tab-text"), s.tr("newTab")).FontSize(12).TextColor(s.ch.muted).SingleLine()
	})
	if b.Clicked() {
		s.NewDocument()
	}
}

// themeMenu é o menu rápido de aparência: modo claro/escuro e esquema de cores.
func (s *Shell) themeMenu(m *ui.Menu) {
	for _, mode := range []struct{ value, key string }{{"system", "themeSystem"}, {"light", "themeLight"}, {"dark", "themeDark"}} {
		if m.Item(s.tr(mode.key)).Radio(s.prefs.ThemeMode == mode.value).Chosen() {
			s.prefs.ThemeMode = mode.value
			s.setPref("themeMode")
		}
	}
	if m.Item(s.tr("carbonDark")).Radio(s.prefs.ThemeMode == "dark" && s.prefs.ColorThemeID == themes.CarbonThemeID).Chosen() {
		s.useCarbon()
	}
	if m.Item(s.tr("terminalGreen")).Radio(s.prefs.ThemeMode == "dark" && s.prefs.ColorThemeID == themes.TerminalThemeID).Chosen() {
		s.useTerminal()
	}
	m.Separator()
	cur := s.currentTheme()
	for _, t := range s.themes {
		if m.Item(t.Name(s.locale.Tag())).Radio(t == cur).Chosen() {
			s.prefs.ColorThemeID = t.ID
			s.setPref("colorThemeId")
		}
	}
	m.Separator()
	if m.Item(s.tr("importUserTheme")).Chosen() {
		s.importTheme()
	}
	if m.Item(s.tr("customTextColorEllipsis")).Chosen() {
		s.openAppearanceSettings()
	}
	if m.Item(s.tr("moreAppearanceOptions")).Chosen() {
		s.openAppearanceSettings()
	}
}

// themeButton fica na barra de status e abre themeMenu.
func (s *Shell) themeButton(c *ui.Context) {
	b := ui.ButtonBase(c.Key("theme")).Padding(1, 6).Radius(c.Theme().Radius).Tooltip(s.tr("themeAndColors")).Label(s.tr("themeAndColors")).Shrink(0)
	if b.Hovered() {
		b.Background(s.ch.hover)
	}
	b.Children(func() { ui.Icon(c.Key("theme-icon"), s.icon("palette")).FontSize(12).TextColor(s.ch.muted) })
	b.Menu(s.themeMenu)
}

// openAppearanceSettings abre as configurações na página Aparência.
func (s *Shell) openAppearanceSettings() {
	s.openSettings()
	if s.settings != nil {
		s.settings.cat = "appearance"
	}
}
