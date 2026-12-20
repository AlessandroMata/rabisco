package shell

import (
	"embed"
	"io/fs"
	"strings"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"

	"nomo/desktop/ui/icons"
)

// locales/pt-BR.json traduz os textos do próprio MyGo (menus do sistema, diálogos, barra de busca,
// menu de edição) com chaves "mygo.<chave>".
//
//go:embed locales/pt-BR.json
var mygoLocales embed.FS

func init() {
	files, err := fs.Sub(mygoLocales, "locales")
	if err != nil {
		panic(err)
	}
	c, err := i18n.NewCatalog(files, "pt-BR")
	if err != nil {
		panic(err)
	}
	i18n.Register(c)
}

// tr retorna o texto da interface (messages.go, somente pt-BR); chave ausente retorna a própria chave.
// args são pares nome/valor que substituem {nome}.
func (s *Shell) tr(key string, args ...string) string {
	v, ok := msgPtBR[key]
	if !ok {
		v = key
	}
	for i := 0; i+1 < len(args); i += 2 {
		v = strings.ReplaceAll(v, "{"+args[i]+"}", args[i+1])
	}
	return v
}

// icon retorna o ícone da interface (ver desktop/ui/icons).
func (s *Shell) icon(name string) *ui.SVG { return icons.Get(name) }
