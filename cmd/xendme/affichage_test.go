package main

import "testing"

func TestChoisirAffichage(t *testing.T) {
	cas := []struct {
		goos                 string
		sansFenetre, sansNav bool
		attendu              affichage
	}{
		{"windows", false, false, enFenetre},
		{"windows", true, false, enNavigateur}, // XENDME_SANS_FENETRE=1
		{"windows", false, true, sansAffichage},
		{"linux", false, false, enNavigateur},
		{"linux", false, true, sansAffichage},
		{"darwin", false, false, enNavigateur},
	}
	for _, c := range cas {
		if got := choisirAffichage(c.goos, c.sansFenetre, c.sansNav); got != c.attendu {
			t.Errorf("choisirAffichage(%s, %v, %v) = %v, attendu %v", c.goos, c.sansFenetre, c.sansNav, got, c.attendu)
		}
	}
}
