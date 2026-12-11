package service

import "testing"

func TestLanguageTag(t *testing.T) {
	for _, ok := range []string{"", "it", "en", "zh", "pt-BR"} {
		if !languageTag.MatchString(ok) {
			t.Errorf("%q should be valid", ok)
		}
	}
	for _, bad := range []string{"IT", "italian", "it_IT", "<script>", "e"} {
		if languageTag.MatchString(bad) {
			t.Errorf("%q should be invalid", bad)
		}
	}
}
