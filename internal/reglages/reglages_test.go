package reglages

import (
	"path/filepath"
	"testing"
)

func TestAllerRetour(t *testing.T) {
	c := filepath.Join(t.TempDir(), "sous", "reglages.json")
	if r := Charger(c); r.Dossier != "" {
		t.Fatal("fichier absent : réglages vides attendus")
	}
	if err := Enregistrer(c, Reglages{Dossier: `D:\Montage`}); err != nil {
		t.Fatal(err)
	}
	if r := Charger(c); r.Dossier != `D:\Montage` {
		t.Fatalf("relu %q", r.Dossier)
	}
}
