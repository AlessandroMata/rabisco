package themes

import "maps"

// CarbonThemeID é o tema escuro "Carbono": cinza médio (meio-termo, não preto), com texto suave. A variante clara
// é a do tema padrão.
const CarbonThemeID = "notepad-carbon"

var carbonDark = map[string]string{
	"background": "#33363B", "surface": "#3D4045", "rail": "#2E3135", "chrome": "#383B40",
	"documentBackground": "#33363B", "sidebarActive": "#4B4F55", "foreground": "#E2E4E7",
	"mutedForeground": "#A2A6AD", "border": "#4C5056", "selection": "#2F4F7F", "hoverBackground": "#42454B",
	"heading": "#ECEDEF", "link": "#7AAEF5", "accent": "#7AAEF5", "accentStrong": "#9BC2FA",
	"accentFill": "#2C4466", "onAccent": "#FFFFFF", "success": "#6CC08B", "warning": "#E5B95C", "danger": "#EF7B7B",
	"blockquoteBorder": "#4A4E55", "blockquoteForeground": "#B5B8BD", "blockquoteBackground": "#393C41",
	"blockquoteClassicBackground": "#393C41",
	"codeBackground":              "#393C41", "codeForeground": "#D7D9DC", "codeBorder": "#4C5056",
	"codeKeyword": "#C792EA", "codeBoolean": "#F78C6C", "codeNumber": "#F78C6C", "codeString": "#A5D6A7",
	"codeOperator": "#89DDFF", "codePunctuation": "#9AA0A6",
	"tableBorder": "#4C5056", "tableHeaderBackground": "#3D4045",
	"titlebarBackground": "#2E3135", "titlebarBorder": "#4C5056", "titlebarForeground": "#D7D9DC",
	"dropdownBackground": "#3D4045", "dropdownBorder": "#4C5056",
	"scrollbarTrack": "#33363B", "scrollbarThumbIdle": "#5F636A80", "scrollbarThumb": "#646870",
	"scrollbarThumbHover": "#5A5F67", "scrollbarThumbActive": "#6A7078",
}

func carbonTheme(base *Theme) *Theme {
	t := &Theme{ID: CarbonThemeID, Version: "1.0.0", Author: "Notepad Gold", StyleProfile: base.StyleProfile, Builtin: true,
		Names: map[string]string{"pt-BR": "Carbono", "en-US": "Carbon"}}
	t.Variants[0] = base.Variants[0]
	t.Variants[1] = base.Variants[1]
	t.Variants[1].Tokens = maps.Clone(base.Variants[1].Tokens)
	maps.Copy(t.Variants[1].Tokens, carbonDark)
	return t
}

func init() { builtin = append(builtin, carbonTheme(builtin[0]), terminalTheme(builtin[0])) }

// TerminalThemeID é o tema "Terminal": fundo carbono com letras verdes, como um terminal antigo (só no escuro;
// a variante clara é a do tema padrão).
const TerminalThemeID = "notepad-terminal"

var terminalDark = map[string]string{
	"documentBackground": "#121412", "background": "#121412", "foreground": "#33FF66", "heading": "#7CFF9E",
	"mutedForeground": "#2BAF52", "link": "#9DFFB5", "accent": "#33FF66", "accentStrong": "#7CFF9E",
	"accentFill": "#1D4D2A", "onAccent": "#0B0F0B", "selection": "#1F5C32", "codeBackground": "#0E100E",
	"codeForeground": "#33FF66", "blockquoteForeground": "#2BAF52", "blockquoteBackground": "#161A16",
	"blockquoteBorder": "#2BAF52", "rail": "#161916", "chrome": "#181B18", "surface": "#1B1F1B", "border": "#244A2E",
}

func terminalTheme(carbon *Theme) *Theme {
	t := carbonTheme(carbon)
	t.ID, t.Names = TerminalThemeID, map[string]string{"pt-BR": "Terminal verde", "en-US": "Terminal Green"}
	maps.Copy(t.Variants[1].Tokens, terminalDark)
	return t
}
