package i18n

import "testing"

func TestAlwaysPortuguese(t *testing.T) {
	for _, pref := range []string{"zh-CN", "en-US", "ja-JP", "system", ""} {
		if got := ResolvePreference(pref, "zh-CN"); got != PtBR {
			t.Errorf("ResolvePreference(%q) = %v", pref, got)
		}
	}
	if got := Text(PtBR, "tray_exit"); got == "" {
		t.Error("tray_exit sem tradução")
	}
	if PtBR.Tag() != "pt-BR" {
		t.Errorf("Tag = %q", PtBR.Tag())
	}
}
