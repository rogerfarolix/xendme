package session

import "testing"

func TestNouveauEstAleatoireEtSurPourUneURL(t *testing.T) {
	vus := map[string]bool{}
	for i := 0; i < 1000; i++ {
		c := Nouveau()
		if len(c) != 22 {
			t.Fatalf("longueur %d, attendu 22", len(c))
		}
		for _, r := range c {
			if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_') {
				t.Fatalf("caractère %q non sûr dans une URL", r)
			}
		}
		if vus[c] {
			t.Fatal("code répété")
		}
		vus[c] = true
	}
}

func TestEgal(t *testing.T) {
	c := Nouveau()
	if !Egal(c, c) {
		t.Fatal("un code doit être égal à lui-même")
	}
	for _, faux := range []string{"", c[:21], c + "x", Nouveau()} {
		if Egal(c, faux) {
			t.Fatalf("%q accepté à tort", faux)
		}
	}
}
