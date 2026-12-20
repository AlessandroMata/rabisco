package shell

import (
	"regexp"
	"strings"

	"github.com/egoist/mygo/ui"
)

// Links no editor de texto: Ctrl+clique (Cmd+clique no macOS) ou "Abrir link" no menu de contexto abre no
// navegador o endereço sob o cursor — link Markdown ou URL solta (http://, https://, www., mailto:).

var bareURL = regexp.MustCompile(`(?i)\b(?:https?://|www\.|mailto:)[^\s<>"'` + "`" + `]+`)

// urlAt retorna a URL solta que contém o deslocamento off (bytes) em text, sem pontuação final.
func urlAt(text string, off int) string {
	if off < 0 || off > len(text) {
		return ""
	}
	start := strings.LastIndexByte(text[:off], '\n') + 1
	end := len(text)
	if i := strings.IndexByte(text[off:], '\n'); i >= 0 {
		end = off + i
	}
	line := text[start:end]
	for _, m := range bareURL.FindAllStringIndex(line, -1) {
		u := strings.TrimRight(line[m[0]:m[1]], ".,;:!?)]}")
		if off-start >= m[0] && off-start <= m[0]+len(u) {
			if strings.HasPrefix(strings.ToLower(u), "www.") {
				u = "https://" + u
			}
			return u
		}
	}
	return ""
}

// sourceLinkAt retorna o destino do link na posição off do editor de texto da aba.
func (s *Shell) sourceLinkAt(tab *Tab, off int) string {
	if !tab.plain {
		tab.syncFromSource()
		if href := tab.Ed.LinkDestinationAt(off); href != "" {
			return href
		}
	}
	return urlAt(tab.Source().Buffer.String(), off)
}

// bindSourceLinks liga o Ctrl+clique do editor de texto à abertura de links (se nada mais usa o gancho).
func (s *Shell) bindSourceLinks(svc ui.Services, tab *Tab) {
	st := tab.Source()
	if st.OnDefinition != nil {
		return
	}
	st.OnDefinition = func(off int) {
		if href := s.sourceLinkAt(tab, off); href != "" {
			s.openLink(svc, tab, href)
		}
	}
}
