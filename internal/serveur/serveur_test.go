package serveur

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func nouveauTest(t *testing.T) (*Serveur, *httptest.Server, string) {
	t.Helper()
	d := t.TempDir()
	s, err := Nouveau(Config{Dossier: d, TailleMax: 50 << 20})
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(s.HandlerTelephone())
	t.Cleanup(ts.Close)
	s.DefinirURLTelephone(ts.URL + "/" + s.CodeTelephone() + "/")
	return s, ts, d
}

func envoyer(t *testing.T, base, nom string, corps []byte) *http.Response {
	t.Helper()
	req, _ := http.NewRequest("PUT", base+"envoi", bytes.NewReader(corps))
	req.Header.Set("X-Nom", url.PathEscape(nom))
	r, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestPageTelephoneDerriereLeCode(t *testing.T) {
	s, ts, _ := nouveauTest(t)
	for chemin, attendu := range map[string]int{
		"/" + s.CodeTelephone() + "/":             200,
		"/" + s.CodeTelephone() + "/app.css":      200,
		"/" + s.CodeTelephone() + "/i18n/fr.json": 200,
		"/":                                    404,
		"/mauvaiscode/":                        404,
		"/" + s.CodeTelephone()[:21] + "/":     404,
		"/" + s.CodePC() + "/":                 404, // le code du PC n'ouvre rien côté téléphone
		"/" + s.CodeTelephone() + "/pc.html":   404,
		"/" + s.CodeTelephone() + "/api/etat":  404,
		"/" + s.CodeTelephone() + "/../web.go": 404,
	} {
		r, err := http.Get(ts.URL + chemin)
		if err != nil {
			t.Fatal(err)
		}
		r.Body.Close()
		if r.StatusCode != attendu {
			t.Errorf("GET %s = %d, attendu %d", chemin, r.StatusCode, attendu)
		}
	}
	r, _ := http.Get(ts.URL + "/" + s.CodeTelephone() + "/")
	for _, en := range []string{"Content-Security-Policy", "X-Content-Type-Options", "Referrer-Policy", "X-Frame-Options"} {
		if r.Header.Get(en) == "" {
			t.Errorf("en-tête %s manquant", en)
		}
	}
}

func TestRedirigeVersLaBarreFinale(t *testing.T) {
	s, ts, _ := nouveauTest(t)
	c := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	r, err := c.Get(ts.URL + "/" + s.CodeTelephone())
	if err != nil {
		t.Fatal(err)
	}
	if r.StatusCode != 302 || r.Header.Get("Location") != "/"+s.CodeTelephone()+"/" {
		t.Fatalf("%d %s", r.StatusCode, r.Header.Get("Location"))
	}
}

func TestEnvoiQualiteOrigine(t *testing.T) {
	s, ts, d := nouveauTest(t)
	corps := make([]byte, 5<<20)
	rand.Read(corps)
	r := envoyer(t, ts.URL+"/"+s.CodeTelephone()+"/", "IMG_0042.MOV", corps)
	var rep map[string]string
	json.NewDecoder(r.Body).Decode(&rep)
	if r.StatusCode != 200 || rep["nom"] != "IMG_0042.MOV" {
		t.Fatalf("%d %v", r.StatusCode, rep)
	}
	recu, err := os.ReadFile(filepath.Join(d, "IMG_0042.MOV"))
	if err != nil {
		t.Fatal(err)
	}
	if sha256.Sum256(recu) != sha256.Sum256(corps) {
		t.Fatal("empreinte SHA-256 différente")
	}
	// Second envoi du même nom : aucun écrasement.
	r = envoyer(t, ts.URL+"/"+s.CodeTelephone()+"/", "IMG_0042.MOV", []byte("autre"))
	json.NewDecoder(r.Body).Decode(&rep)
	if rep["nom"] != "IMG_0042_1.MOV" {
		t.Fatalf("second nom %v", rep)
	}
}

func TestEnvoiRefuse(t *testing.T) {
	s, ts, d := nouveauTest(t)
	base := ts.URL + "/" + s.CodeTelephone() + "/"
	if r := envoyer(t, base, "virus.exe", []byte("MZ")); r.StatusCode != 415 {
		t.Errorf("exe : %d", r.StatusCode)
	}
	if r := envoyer(t, base, "../../evade.mp4", []byte("x")); r.StatusCode != 200 {
		t.Errorf("chemin : %d", r.StatusCode)
	}
	if _, err := os.Stat(filepath.Join(d, "evade.mp4")); err != nil {
		t.Error("le fichier doit atterrir dans le dossier, sous son seul nom")
	}
	if r := envoyer(t, base, "gros.mp4", make([]byte, 51<<20)); r.StatusCode != 413 {
		t.Errorf("trop gros : %d", r.StatusCode)
	}
	if r := envoyer(t, ts.URL+"/fauxcode/", "a.mp4", []byte("x")); r.StatusCode != 404 {
		t.Errorf("faux code : %d", r.StatusCode)
	}
	entrees, _ := os.ReadDir(d)
	for _, e := range entrees {
		if strings.HasSuffix(e.Name(), ".exe") || e.Name() == "gros.mp4" {
			t.Errorf("fichier refusé présent : %s", e.Name())
		}
	}
}

func TestPagePCSeulementParSonHote(t *testing.T) {
	s, _, _ := nouveauTest(t)
	ts := httptest.NewServer(nil)
	defer ts.Close()
	hote := strings.TrimPrefix(ts.URL, "http://")
	ts.Config.Handler = s.HandlerPC(hote)

	r, _ := http.Get(ts.URL + "/" + s.CodePC() + "/api/etat")
	var e map[string]any
	json.NewDecoder(r.Body).Decode(&e)
	if r.StatusCode != 200 || e["url"] == "" {
		t.Fatalf("état : %d %v", r.StatusCode, e)
	}
	r, _ = http.Get(ts.URL + "/" + s.CodePC() + "/qr.svg")
	b, _ := io.ReadAll(r.Body)
	if r.StatusCode != 200 || !bytes.HasPrefix(b, []byte("<svg")) {
		t.Fatalf("qr : %d", r.StatusCode)
	}
	// Un autre nom d'hôte (attaque par rebinding DNS) est refusé.
	req, _ := http.NewRequest("GET", ts.URL+"/"+s.CodePC()+"/api/etat", nil)
	req.Host = "piege.example:80"
	r, _ = http.DefaultClient.Do(req)
	if r.StatusCode != 403 {
		t.Fatalf("hôte étranger : %d", r.StatusCode)
	}
	// Le code du téléphone n'ouvre pas la page du PC.
	r, _ = http.Get(ts.URL + "/" + s.CodeTelephone() + "/api/etat")
	if r.StatusCode != 404 {
		t.Fatalf("code téléphone sur le PC : %d", r.StatusCode)
	}
}
