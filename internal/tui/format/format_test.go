package format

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
		got, err := ParseEuros(tt.in)
		if (err != nil) != tt.wantErr {
			t.Errorf("ParseEuros(%q) erreur = %v, erreur attendue = %v", tt.in, err, tt.wantErr)
			continue
		}
		if got != tt.want {
			t.Errorf("ParseEuros(%q) = %d, attendu %d", tt.in, got, tt.want)
		}
	}
}

func TestOptionalEuros(t *testing.T) {
	if v, err := OptionalEuros("  "); v != nil || err != nil {
		t.Errorf("OptionalEuros(vide) = %v, %v ; attendu nil, nil", v, err)
	}
	if v, err := OptionalEuros("3,20"); err != nil || v == nil || *v != 320 {
		t.Errorf("OptionalEuros(\"3,20\") = %v, %v ; attendu 320", v, err)
	}
	if _, err := OptionalEuros("x"); err == nil {
		t.Error("OptionalEuros(\"x\") : une erreur était attendue")
	}
}

func TestEuros(t *testing.T) {
	tests := map[int64]string{0: "0,00 €", 5: "0,05 €", 4410: "44,10 €", 17999: "179,99 €"}
	for in, want := range tests {
		if got := Euros(in); got != want {
			t.Errorf("Euros(%d) = %q, attendu %q", in, got, want)
		}
	}
}
