package main

import "testing"

func TestChoisirAffichage(t *testing.T) {
	cas := []struct {
		goos                          string
		sansFenetre, sansNav, webview bool
		attendu                       affichage
	}{
		{"windows", false, false, true, enFenetre},
		{"windows", false, false, false, enNavigateur}, // WebView2 absent : navigateur, jamais de fenêtre cassée
		{"windows", true, false, true, enNavigateur},   // XENDME_SANS_FENETRE=1
		{"windows", false, true, true, sansAffichage},
		{"linux", false, false, false, enNavigateur},
		{"linux", false, true, false, sansAffichage},
		{"darwin", false, false, false, enNavigateur},
	}
	for _, c := range cas {
		if got := choisirAffichage(c.goos, c.sansFenetre, c.sansNav, c.webview); got != c.attendu {
			t.Errorf("choisirAffichage(%s, %v, %v, %v) = %v, attendu %v", c.goos, c.sansFenetre, c.sansNav, c.webview, got, c.attendu)
		}
	}
}
