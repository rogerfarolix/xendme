package serveur

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
)

func TestDuPCVersLeTelephone(t *testing.T) {
	s, ts, _ := nouveauTest(t)
	pc := httptest.NewServer(nil)
	defer pc.Close()
	pc.Config.Handler = s.HandlerPC(strings.TrimPrefix(pc.URL, "http://"))
	basePC := pc.URL + "/" + s.CodePC() + "/"
	baseTel := ts.URL + "/" + s.CodeTelephone() + "/"

	corps := aleatoire(3<<20 + 7)
	req, _ := http.NewRequest("PUT", basePC+"api/partages?nom="+url.QueryEscape("Montage final été.mp4"), bytes.NewReader(corps))
	r, err := http.DefaultClient.Do(req)
	if err != nil || r.StatusCode != 201 {
		t.Fatalf("ajout : %v %d", err, r.StatusCode)
	}
	var p Partage
	json.NewDecoder(r.Body).Decode(&p)

	// Le téléphone voit le fichier.
	r, _ = http.Get(baseTel + "api/partages")
	var liste []Partage
	json.NewDecoder(r.Body).Decode(&liste)
	if len(liste) != 1 || liste[0].Nom != "Montage final été.mp4" || liste[0].Taille != int64(len(corps)) {
		t.Fatalf("liste : %+v", liste)
	}

	// Téléchargement complet : mêmes octets, en pièce jointe.
	lien := baseTel + "partages/" + p.ID + "/" + url.PathEscape(p.Nom)
	r, _ = http.Get(lien)
	b, _ := io.ReadAll(r.Body)
	if sha256.Sum256(b) != sha256.Sum256(corps) {
		t.Fatal("empreinte différente au téléchargement")
	}
	if cd := r.Header.Get("Content-Disposition"); !strings.HasPrefix(cd, "attachment;") {
		t.Fatalf("Content-Disposition %q", cd)
	}

	// Reprise : seulement la fin, avec If-Range.
	req, _ = http.NewRequest("GET", lien, nil)
	req.Header.Set("Range", "bytes=1000000-")
	req.Header.Set("If-Range", r.Header.Get("ETag"))
	r2, _ := http.DefaultClient.Do(req)
	fin, _ := io.ReadAll(r2.Body)
	if r2.StatusCode != 206 || !bytes.Equal(fin, corps[1000000:]) {
		t.Fatalf("reprise : %d, %d octets", r2.StatusCode, len(fin))
	}

	// Le PC retire le fichier : il disparaît pour le téléphone et du disque.
	req, _ = http.NewRequest("DELETE", basePC+"api/partages/"+p.ID, nil)
	if r, _ = http.DefaultClient.Do(req); r.StatusCode != 204 {
		t.Fatalf("retrait : %d", r.StatusCode)
	}
	if r, _ = http.Get(lien); r.StatusCode != 404 {
		t.Fatalf("après retrait : %d", r.StatusCode)
	}
	s.Fermer()
	if _, err := os.Stat(s.temp); !os.IsNotExist(err) {
		t.Fatal("le dossier temporaire doit disparaître en fermant")
	}
}

func TestPartageRefuse(t *testing.T) {
	s, ts, _ := nouveauTest(t)
	pc := httptest.NewServer(nil)
	defer pc.Close()
	pc.Config.Handler = s.HandlerPC(strings.TrimPrefix(pc.URL, "http://"))
	basePC := pc.URL + "/" + s.CodePC() + "/"
	for nom, attendu := range map[string]int{"": 400, "..": 400} {
		req, _ := http.NewRequest("PUT", basePC+"api/partages?nom="+url.QueryEscape(nom), strings.NewReader("x"))
		if r, _ := http.DefaultClient.Do(req); r.StatusCode != attendu {
			t.Errorf("%q : %d", nom, r.StatusCode)
		}
	}
	// Le téléphone ne peut ni déposer ni retirer.
	baseTel := ts.URL + "/" + s.CodeTelephone() + "/"
	req, _ := http.NewRequest("PUT", baseTel+"api/partages?nom=a.mp4", strings.NewReader("x"))
	if r, _ := http.DefaultClient.Do(req); r.StatusCode != 405 {
		t.Errorf("dépôt depuis le téléphone : %d", r.StatusCode)
	}
	if r, _ := http.Get(baseTel + "partages/inconnu/a.mp4"); r.StatusCode != 404 {
		t.Errorf("identifiant inconnu : %d", r.StatusCode)
	}
}

// Un fichier partagé n'est jamais affiché ni exécuté par le navigateur du téléphone : une page HTML
// partagée ne doit pas pouvoir lancer de script avec les droits de la page XendMe.
func TestPartageDeNimporteQuelFichierSansRendu(t *testing.T) {
	s, ts, _ := nouveauTest(t)
	pc := httptest.NewServer(nil)
	defer pc.Close()
	pc.Config.Handler = s.HandlerPC(strings.TrimPrefix(pc.URL, "http://"))
	basePC := pc.URL + "/" + s.CodePC() + "/"
	baseTel := ts.URL + "/" + s.CodeTelephone() + "/"
	for nom, type_ := range map[string]string{"piege.html": "application/octet-stream", "outil.exe": "application/octet-stream", "clip.mp4": "video/mp4", "photo.jpg": "image/jpeg"} {
		req, _ := http.NewRequest("PUT", basePC+"api/partages?nom="+url.QueryEscape(nom), strings.NewReader("<script>alert(1)</script>"))
		r, err := http.DefaultClient.Do(req)
		if err != nil || r.StatusCode != 201 {
			t.Fatalf("%s : ajout %v %d", nom, err, r.StatusCode)
		}
		var p Partage
		json.NewDecoder(r.Body).Decode(&p)
		r, _ = http.Get(baseTel + "partages/" + p.ID + "/" + url.PathEscape(p.Nom))
		if ct := r.Header.Get("Content-Type"); ct != type_ {
			t.Errorf("%s : Content-Type %q, attendu %q", nom, ct, type_)
		}
		if csp := r.Header.Get("Content-Security-Policy"); !strings.Contains(csp, "sandbox") {
			t.Errorf("%s : CSP %q sans sandbox", nom, csp)
		}
		if cd := r.Header.Get("Content-Disposition"); !strings.HasPrefix(cd, "attachment;") {
			t.Errorf("%s : Content-Disposition %q", nom, cd)
		}
	}
}
