package shell

import (
	"os"
	"testing"
)

// TestMain liga o modo acadêmico para que os testes existentes de LaTeX/Typst/Scholar continuem válidos; os
// testes do modo de notas o desligam localmente (withoutAcademic).
func TestMain(m *testing.M) {
	academicFeatures = true
	os.Exit(m.Run())
}

func withoutAcademic(t *testing.T) {
	academicFeatures = false
	t.Cleanup(func() { academicFeatures = true })
}
