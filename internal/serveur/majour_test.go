package serveur

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func pageDuPC(t *testing.T, cfg Config) (*Serveur, string, string) {
	t.Helper()
	cfg.Dossier = t.TempDir()
	s, err := Nouveau(cfg)
	if err != nil {
		t.Fatal(err)
	}
	pc := httptest.NewServer(nil)
	t.Cleanup(pc.Close)
	pc.Config.Handler = s.HandlerPC(strings.TrimPrefix(pc.URL, "http://"))
	tel := httptest.NewServer(s.HandlerTelephone())
	t.Cleanup(tel.Close)
	return s, pc.URL + "/" + s.CodePC() + "/", tel.URL + "/" + s.CodeTelephone() + "/"
}

func lireEtat(t *testing.T, base string) map[string]any {
	t.Helper()
	r, err := http.Get(base + "api/etat")
	if err != nil {
		t.Fatal(err)
	}
	var e map[string]any
	json.NewDecoder(r.Body).Decode(&e)
	return e
}

func TestMiseAJourAnnonceeSurLaPageDuPC(t *testing.T) {
	s, base, _ := pageDuPC(t, Config{Version: "1.2.0", VerifierMiseAJour: true})
	if e := lireEtat(t, base); e["version"] != "1.2.0" || e["miseAJour"] != "" || e["verifierMiseAJour"] != true {
		t.Fatalf("avant : %v %v %v", e["version"], e["miseAJour"], e["verifierMiseAJour"])
	}
	s.AnnoncerMiseAJour("1.3.0")
	if e := lireEtat(t, base); e["miseAJour"] != "1.3.0" {
		t.Fatalf("après : %v", e["miseAJour"])
	}
}

func TestReglageDesMisesAJourDepuisLePC(t *testing.T) {
	var recu []bool
	_, base, baseTel := pageDuPC(t, Config{Version: "1.2.0", VerifierMiseAJour: true,
		AuChangementMiseAJour: func(v bool) error { recu = append(recu, v); return nil }})
	r, _ := http.Post(base+"api/reglages", "application/json", strings.NewReader(`{"verifierMiseAJour":false}`))
	if r.StatusCode != 204 || len(recu) != 1 || recu[0] {
		t.Fatalf("désactivation : %d %v", r.StatusCode, recu)
	}
	if e := lireEtat(t, base); e["verifierMiseAJour"] != false {
		t.Fatalf("état : %v", e["verifierMiseAJour"])
	}
	if r, _ = http.Post(base+"api/reglages", "application/json", strings.NewReader(`pas du json`)); r.StatusCode != 400 {
		t.Fatalf("corps illisible : %d", r.StatusCode)
	}
	// Le téléphone ne touche pas aux réglages du PC.
	if r, _ = http.Post(baseTel+"api/reglages", "application/json", strings.NewReader(`{"verifierMiseAJour":true}`)); r.StatusCode == 204 || len(recu) != 1 {
		t.Fatalf("depuis le téléphone : %d %v", r.StatusCode, recu)
	}
}

func TestOuvrirLaPageDeTelechargement(t *testing.T) {
	var ouvert []string
	ancien := ouvrirLien
	ouvrirLien = func(u string) error { ouvert = append(ouvert, u); return nil }
	t.Cleanup(func() { ouvrirLien = ancien })
	_, base, baseTel := pageDuPC(t, Config{Version: "1.2.0"})
	// Le corps est ignoré : seule l'adresse fixe du site peut être ouverte.
	r, _ := http.Post(base+"api/site", "text/plain", strings.NewReader("https://exemple.invalid/piege"))
	if r.StatusCode != 204 || len(ouvert) != 1 || ouvert[0] != "https://xendme.nealix.org/#telecharger" {
		t.Fatalf("%d %v", r.StatusCode, ouvert)
	}
	if r, _ = http.Post(baseTel+"api/site", "text/plain", nil); r.StatusCode == 204 || len(ouvert) != 1 {
		t.Fatalf("depuis le téléphone : %d %v", r.StatusCode, ouvert)
	}
}
