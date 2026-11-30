package admin

import "testing"

// Les tests de ParseEuros sont dans internal/tui/format.

func TestParseVAT(t *testing.T) {
	for _, ok := range []string{"0", "20", "100", " 5 "} {
		if _, err := parseVAT(ok); err != nil {
			t.Errorf("parseVAT(%q) : erreur inattendue %v", ok, err)
		}
	}
	for _, bad := range []string{"-1", "101", "5.5", "abc", ""} {
		if _, err := parseVAT(bad); err == nil {
			t.Errorf("parseVAT(%q) : une erreur était attendue", bad)
		}
	}
}
