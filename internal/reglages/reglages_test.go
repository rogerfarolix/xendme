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

func TestMisesAJourActiveesParDefaut(t *testing.T) {
	c := filepath.Join(t.TempDir(), "reglages.json")
	if Charger(c).SansMiseAJour {
		t.Fatal("la vérification des mises à jour doit être active par défaut")
	}
	Enregistrer(c, Reglages{Dossier: "x", SansMiseAJour: true})
	if r := Charger(c); !r.SansMiseAJour || r.Dossier != "x" {
		t.Fatalf("relu %+v", r)
	}
}
