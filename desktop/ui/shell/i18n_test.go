package shell

import "testing"

// TestPortugueseMessages: tr retorna o texto em português e substitui os marcadores.
func TestPortugueseMessages(t *testing.T) {
	s := &Shell{}
	if got := s.tr("renameTab"); got != "Renomear aba" {
		t.Errorf("tr = %q", got)
	}
	if got := s.tr("tabExported", "path", "/x.md"); got != "Aba exportada para /x.md" {
		t.Errorf("tr = %q", got)
	}
	if got := s.tr("chave-inexistente"); got != "chave-inexistente" {
		t.Errorf("tr = %q", got)
	}
}
