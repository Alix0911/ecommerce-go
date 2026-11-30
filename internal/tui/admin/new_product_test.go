package admin

import "testing"

func TestParseEuros(t *testing.T) {
	tests := []struct {
		in      string
		want    int64
		wantErr bool
	}{
		{"12,50", 1250, false},
		{"12.50", 1250, false},
		{"12,5", 1250, false},
		{"12", 1200, false},
		{" 0,99 ", 99, false},
		{"0", 0, false},
		{"12,345", 0, true}, // plus de 2 décimales
		{"-3", 0, true},
		{"abc", 0, true},
		{"", 0, true},
		{",50", 0, true},
		{"12,-5", 0, true},
	}
	for _, tt := range tests {
		got, err := parseEuros(tt.in)
		if (err != nil) != tt.wantErr {
			t.Errorf("parseEuros(%q) erreur = %v, erreur attendue = %v", tt.in, err, tt.wantErr)
			continue
		}
		if got != tt.want {
			t.Errorf("parseEuros(%q) = %d, attendu %d", tt.in, got, tt.want)
		}
	}
}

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
