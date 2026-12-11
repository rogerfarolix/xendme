package serveur

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rogerfarolix/xendme/web"
)

// Tests dédiés aux exigences de sécurité du cahier des charges.

func TestCheminsPiegesDansLURL(t *testing.T) {
	s, ts, _ := nouveauTest(t)
	code := s.CodeTelephone()
	for _, chemin := range []string{
		"/" + code + "/%2e%2e/%2e%2e/go.mod",
		"/" + code + "/..%2f..%2fgo.mod",
		"/" + code + "/i18n/..%2f..%2fserveur.go",
		"/" + code + "/%2e%2e%5c%2e%2e%5cgo.mod",
		"/" + code + "/pc.html",
		"/" + code + "/web.go",
		"/" + code + "%00/",
	} {
		r, err := http.Get(ts.URL + chemin)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(r.Body)
		r.Body.Close()
		if r.StatusCode == 200 && (bytes.Contains(b, []byte("module xendme")) || bytes.Contains(b, []byte("package "))) {
			t.Errorf("%s a servi un fichier source", chemin)
		}
		if r.StatusCode == 200 && strings.HasSuffix(chemin, "pc.html") {
			t.Errorf("la page du PC est servie côté téléphone")
		}
	}
}

func TestEnTetesDeSecuriteSurToutesLesReponses(t *testing.T) {
	s, ts, _ := nouveauTest(t)
	for _, chemin := range []string{"/", "/faux/", "/" + s.CodeTelephone() + "/", "/" + s.CodeTelephone() + "/api/partages"} {
		r, _ := http.Get(ts.URL + chemin)
		r.Body.Close()
		csp := r.Header.Get("Content-Security-Policy")
		if !strings.Contains(csp, "default-src 'self'") || !strings.Contains(csp, "frame-ancestors 'none'") {
			t.Errorf("%s : CSP %q", chemin, csp)
		}
		if r.Header.Get("Referrer-Policy") != "no-referrer" || r.Header.Get("X-Content-Type-Options") != "nosniff" {
			t.Errorf("%s : en-têtes manquants", chemin)
		}
		if r.Header.Get("Access-Control-Allow-Origin") != "" {
			t.Errorf("%s : CORS ouvert", chemin)
		}
	}
}

func TestPagePCRefuseTousLesAutresHotes(t *testing.T) {
	s, _, _ := nouveauTest(t)
	pc := httptest.NewServer(nil)
	defer pc.Close()
	hote := strings.TrimPrefix(pc.URL, "http://")
	pc.Config.Handler = s.HandlerPC(hote)
	port := hote[strings.LastIndex(hote, ":"):]
	for _, h := range []string{"localhost" + port, "piege.example" + port, "127.0.0.1", "127.0.0.1:1", "192.168.1.10" + port} {
		req, _ := http.NewRequest("GET", pc.URL+"/"+s.CodePC()+"/api/etat", nil)
		req.Host = h
		r, _ := http.DefaultClient.Do(req)
		if r.StatusCode != 403 {
			t.Errorf("hôte %q : %d, attendu 403", h, r.StatusCode)
		}
	}
	// Changer de dossier exige aussi le bon hôte (un site piégé ne peut pas rediriger les fichiers).
	req, _ := http.NewRequest("POST", pc.URL+"/"+s.CodePC()+"/api/dossier", strings.NewReader(`{"dossier":"C:\\piege"}`))
	req.Host = "piege.example" + port
	if r, _ := http.DefaultClient.Do(req); r.StatusCode != 403 {
		t.Errorf("changement de dossier par un autre hôte : %d", r.StatusCode)
	}
}

func TestNomDeFichierPiegeNeDevientPasDuHTML(t *testing.T) {
	s, ts, d := nouveauTest(t)
	c := client{t, ts.URL + "/" + s.CodeTelephone() + "/"}
	_, rep := c.creer(`<img src=x onerror=alert(1)>"'.mp4`, 1, 0)
	_, fin := c.morceau(rep["id"].(string), 0, []byte{1})
	nom := fin["nom"].(string)
	if strings.ContainsAny(nom, `<>"'`) {
		t.Fatalf("caractères dangereux conservés : %q", nom)
	}
	if _, err := os.Stat(filepath.Join(d, nom)); err != nil {
		t.Fatal(err)
	}
	// Les pages n'insèrent jamais de nom de fichier comme du HTML.
	for _, f := range []string{"telephone.js", "recevoir.js", "pc.js", "partager.js", "commun.js"} {
		b, err := web.Fichiers.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, interdit := range []string{"innerHTML", "outerHTML", "document.write", "eval("} {
			if bytes.Contains(b, []byte(interdit)) {
				t.Errorf("%s utilise %s", f, interdit)
			}
		}
	}
}

func TestPagesSansRessourceExterne(t *testing.T) {
	for _, f := range []string{"telephone.html", "pc.html", "app.css", "i18n.js", "commun.js", "telephone.js", "recevoir.js", "pc.js", "partager.js"} {
		b, _ := web.Fichiers.ReadFile(f)
		for _, externe := range []string{"http://", "https://", "//fonts.", "//cdn"} {
			if bytes.Contains(b, []byte(externe)) {
				t.Errorf("%s contient une ressource externe (%s)", f, externe)
			}
		}
	}
}

func TestDemandesDEnvoiDemesurees(t *testing.T) {
	s, ts, _ := nouveauTest(t)
	c := client{t, ts.URL + "/" + s.CodeTelephone() + "/"}
	// Corps JSON géant : lu sur 8 Ko au plus, donc refusé.
	gros := `{"nom":"` + strings.Repeat("a", 1<<20) + `.mp4","taille":1}`
	if code, _ := c.appel("POST", "api/envois", strings.NewReader(gros)); code != 400 {
		t.Errorf("JSON géant : %d", code)
	}
	b, _ := json.Marshal(demandeEnvoi{Nom: strings.Repeat("é", 600) + ".mp4", Taille: 1})
	if code, _ := c.appel("POST", "api/envois", bytes.NewReader(b)); code != 400 {
		t.Errorf("nom trop long : %d", code)
	}
	if code, _ := c.creer("neg.mp4", -5, 0); code != 413 {
		t.Errorf("taille négative : %d", code)
	}
	_, rep := c.creer("m.mp4", 10, 0)
	id := rep["id"].(string)
	for _, q := range []string{"debut=-1&crc=0", "debut=abc&crc=0", "debut=0&crc=zz", "debut=0"} {
		if code, _ := c.appel("PUT", "api/envois/"+id+"?"+q, strings.NewReader("12345")); code != 400 {
			t.Errorf("%s : %d", q, code)
		}
	}
}

func TestEnvoisAbandonnesNeBloquentPas(t *testing.T) {
	s, ts, d := nouveauTest(t)
	c := client{t, ts.URL + "/" + s.CodeTelephone() + "/"}
	ids := []string{}
	for i := 0; i < envoisOuverts; i++ {
		_, rep := c.creer("x.mp4", 10, int64(i))
		ids = append(ids, rep["id"].(string))
	}
	if code, _ := c.creer("vrai.mp4", 10, 9999); code != 429 {
		t.Fatalf("201e envoi ouvert : %d, attendu 429", code)
	}
	// Une demi-heure sans activité plus tard, les envois abandonnés sont effacés.
	s.mu.Lock()
	for _, e := range s.envois {
		e.activite.Store(time.Now().Add(-dureeAbandon - time.Minute).UnixMilli())
	}
	s.mu.Unlock()
	if code, _ := c.creer("vrai.mp4", 10, 9999); code != 201 {
		t.Fatalf("après expiration : %d", code)
	}
	if code, _ := c.appel("GET", "api/envois/"+ids[0], nil); code != 404 {
		t.Fatalf("envoi abandonné encore connu : %d", code)
	}
	parts, _ := os.ReadDir(s.dossierPartiel(d))
	if len(parts) != 1 {
		t.Fatalf("%d fichiers partiels, attendu 1", len(parts))
	}
}

func TestRestesDUnXendMeTueSontEffaces(t *testing.T) {
	mort := filepath.Join(os.TempDir(), fmt.Sprintf("%s%d-test", prefixeTemp, 999999))
	vivant := filepath.Join(os.TempDir(), fmt.Sprintf("%s%d-test", prefixeTemp, os.Getpid()))
	for _, d := range []string{mort, vivant} {
		os.MkdirAll(d, 0o755)
		os.WriteFile(filepath.Join(d, "a.mp4"), []byte("x"), 0o644)
	}
	defer os.RemoveAll(vivant)
	nettoyerRestes()
	if _, err := os.Stat(mort); !os.IsNotExist(err) {
		t.Error("le dossier d'un XendMe arrêté doit être effacé")
	}
	if _, err := os.Stat(vivant); err != nil {
		t.Error("le dossier d'un XendMe ouvert doit être gardé")
	}
}

func TestListeDesRecusPlafonnee(t *testing.T) {
	s, _, _ := nouveauTest(t)
	pc := httptest.NewServer(nil)
	defer pc.Close()
	pc.Config.Handler = s.HandlerPC(strings.TrimPrefix(pc.URL, "http://"))
	s.mu.Lock()
	for i := 0; i < 5000; i++ {
		s.recus = append(s.recus, Recu{Nom: "a.jpg", Taille: 1})
	}
	s.mu.Unlock()
	r, _ := http.Get(pc.URL + "/" + s.CodePC() + "/api/etat")
	var e struct {
		Recus []Recu
		Total int `json:"totalRecus"`
	}
	json.NewDecoder(r.Body).Decode(&e)
	if len(e.Recus) != recusAffiches || e.Total != 5000 {
		t.Fatalf("%d reçus renvoyés, total %d", len(e.Recus), e.Total)
	}
}

func TestDeuxiemeInstanceNEffacePasLesEnvoisDeLaPremiere(t *testing.T) {
	d := t.TempDir()
	a, err := Nouveau(Config{Dossier: d, TailleMax: 50 << 20})
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(a.HandlerTelephone())
	defer ts.Close()
	c := client{t, ts.URL + "/" + a.CodeTelephone() + "/"}
	_, rep := c.creer("en-cours.mp4", 10, 1)
	id := rep["id"].(string)
	c.morceau(id, 0, []byte("12345"))

	if _, err := Nouveau(Config{Dossier: d, TailleMax: 50 << 20}); err != nil {
		t.Fatal(err)
	}
	// La première instance doit pouvoir finir son envoi.
	if code, rep := c.morceau(id, 5, []byte("67890")); code != 200 || rep["fini"] != true {
		t.Fatalf("envoi de la première instance cassé par la seconde : %d %v", code, rep)
	}
}

func TestRestesPartielsDUneInstanceArreteeEffaces(t *testing.T) {
	d := t.TempDir()
	mort := filepath.Join(d, ".xendme-partiel", "999999-ancien")
	os.MkdirAll(mort, 0o755)
	os.WriteFile(filepath.Join(mort, "x.part"), []byte("x"), 0o644)
	if _, err := Nouveau(Config{Dossier: d}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(mort); !os.IsNotExist(err) {
		t.Fatal("les envois inachevés d'une instance arrêtée doivent être effacés")
	}
}
