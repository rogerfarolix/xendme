package serveur

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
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

func TestInfosDuPCPourLeTelephone(t *testing.T) {
	s, ts, _ := nouveauTest(t)
	r, err := http.Get(ts.URL + "/" + s.CodeTelephone() + "/api/infos")
	if err != nil {
		t.Fatal(err)
	}
	var infos map[string]string
	json.NewDecoder(r.Body).Decode(&infos)
	if r.StatusCode != 200 || infos["pc"] == "" {
		t.Fatalf("infos : %d %v", r.StatusCode, infos)
	}
	// Rien de plus que le nom : ni dossier, ni chemin.
	if len(infos) != 1 {
		t.Fatalf("infos en trop : %v", infos)
	}
}
