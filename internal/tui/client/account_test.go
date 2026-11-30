package client

import "testing"

func TestValidCode(t *testing.T) {
	for _, ok := range []string{"123456", "000000", " 042133 "} {
		if err := validCode(ok); err != nil {
			t.Errorf("validCode(%q) : erreur inattendue %v", ok, err)
		}
	}
	for _, bad := range []string{"", "12345", "1234567", "12a456", "12 456"} {
		if err := validCode(bad); err == nil {
			t.Errorf("validCode(%q) : une erreur était attendue", bad)
		}
	}
}

func TestValidEmail(t *testing.T) {
	for _, ok := range []string{"a@b.fr", " client@shop.fr "} {
		if err := validEmail(ok); err != nil {
			t.Errorf("validEmail(%q) : erreur inattendue %v", ok, err)
		}
	}
	for _, bad := range []string{"", "pasunemail", "a@"} {
		if err := validEmail(bad); err == nil {
			t.Errorf("validEmail(%q) : une erreur était attendue", bad)
		}
	}
}

func TestValidPassword(t *testing.T) {
	if validPassword("1234567") == nil {
		t.Error("7 caractères : une erreur était attendue")
	}
	if err := validPassword("12345678"); err != nil {
		t.Errorf("8 caractères : erreur inattendue %v", err)
	}
}

func TestSameAs(t *testing.T) {
	pw := "secret123"
	check := sameAs(&pw)
	if err := check("secret123"); err != nil {
		t.Errorf("mots de passe identiques : erreur inattendue %v", err)
	}
	if check("autre") == nil {
		t.Error("mots de passe différents : une erreur était attendue")
	}
	// la validation lit la valeur ACTUELLE de pw (c'est ce qui se passe
	// quand l'utilisateur modifie le champ mot de passe)
	pw = "autre"
	if err := check("autre"); err != nil {
		t.Errorf("après modification de pw : erreur inattendue %v", err)
	}
}
