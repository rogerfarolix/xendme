package serveur

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

type client struct {
	t    *testing.T
	base string
}

func (c client) appel(methode, chemin string, corps io.Reader) (int, map[string]any) {
	c.t.Helper()
	req, _ := http.NewRequest(methode, c.base+chemin, corps)
	r, err := http.DefaultClient.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer r.Body.Close()
	var rep map[string]any
	json.NewDecoder(r.Body).Decode(&rep)
	return r.StatusCode, rep
}

func (c client) creer(nom string, taille int64, modifie int64) (int, map[string]any) {
	b, _ := json.Marshal(demandeEnvoi{Nom: nom, Taille: taille, Modifie: modifie})
	return c.appel("POST", "api/envois", bytes.NewReader(b))
}

func (c client) morceau(id string, debut int64, b []byte) (int, map[string]any) {
	return c.appel("PUT", fmt.Sprintf("api/envois/%s?debut=%d&crc=%x", id, debut, crc32.ChecksumIEEE(b)), bytes.NewReader(b))
}

func aleatoire(n int) []byte {
	b := make([]byte, n)
	rand.Read(b)
	return b
}

func TestEnvoiParMorceauxQualiteEtDate(t *testing.T) {
	s, ts, d := nouveauTest(t)
	c := client{t, ts.URL + "/" + s.CodeTelephone() + "/"}
	corps := aleatoire(5<<20 + 123)
	date := time.Date(2026, 7, 14, 18, 30, 0, 0, time.UTC)
	code, rep := c.creer("IMG_0042.MOV", int64(len(corps)), date.UnixMilli())
	if code != 201 {
		t.Fatalf("création %d %v", code, rep)
	}
	id := rep["id"].(string)
	const m = 2 << 20
	for debut := 0; debut < len(corps); debut += m {
		fin := min(debut+m, len(corps))
		code, rep = c.morceau(id, int64(debut), corps[debut:fin])
		if code != 200 || int(rep["recu"].(float64)) != fin {
			t.Fatalf("morceau %d : %d %v", debut, code, rep)
		}
	}
	if rep["fini"] != true || rep["nom"] != "IMG_0042.MOV" {
		t.Fatalf("fin : %v", rep)
	}
	chemin := filepath.Join(d, "IMG_0042.MOV")
	recu, _ := os.ReadFile(chemin)
	if sha256.Sum256(recu) != sha256.Sum256(corps) {
		t.Fatal("empreinte SHA-256 différente")
	}
	if fi, _ := os.Stat(chemin); !fi.ModTime().Equal(date) {
		t.Fatalf("date %v, attendu %v", fi.ModTime(), date)
	}
	if _, err := os.Stat(filepath.Join(s.dossierPartiel(d), id+".part")); !os.IsNotExist(err) {
		t.Fatal("le fichier partiel doit disparaître")
	}
	// Le même fichier renvoyé après la fin : nouvel envoi, aucun écrasement.
	_, rep = c.creer("IMG_0042.MOV", 1, date.UnixMilli()+1)
	c.morceau(rep["id"].(string), 0, []byte{7})
	if _, err := os.Stat(filepath.Join(d, "IMG_0042_1.MOV")); err != nil {
		t.Fatal("second fichier attendu sous IMG_0042_1.MOV")
	}
}

func TestRepriseApresCoupure(t *testing.T) {
	s, ts, d := nouveauTest(t)
	c := client{t, ts.URL + "/" + s.CodeTelephone() + "/"}
	corps := aleatoire(3 << 20)
	_, rep := c.creer("coupure.mp4", int64(len(corps)), 1)
	id := rep["id"].(string)

	// Morceau annoncé entier, mais la connexion coupe à 1 Mo.
	conn, err := net.Dial("tcp", strings.TrimPrefix(ts.URL, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	fmt.Fprintf(conn, "PUT /%s/api/envois/%s?debut=0&crc=%x HTTP/1.1\r\nHost: x\r\nContent-Length: %d\r\n\r\n",
		s.CodeTelephone(), id, crc32.ChecksumIEEE(corps), len(corps))
	conn.Write(corps[:1<<20])
	time.Sleep(200 * time.Millisecond)
	conn.Close()

	// Le téléphone revient : même fichier, même identifiant. Le morceau coupé a été retiré :
	// on reprend à 0 Mo, pas à 1 Mo, car ce bout n'a pas pu être vérifié.
	time.Sleep(300 * time.Millisecond)
	_, rep = c.creer("coupure.mp4", int64(len(corps)), 1)
	if rep["id"] != id {
		t.Fatalf("reprise : nouvel identifiant %v", rep["id"])
	}
	if recu := int64(rep["recu"].(float64)); recu != 0 {
		t.Fatalf("reçu après coupure %d, attendu 0", recu)
	}
	// Premier morceau complet, puis la suite.
	if code, rep := c.morceau(id, 0, corps[:1<<20]); code != 200 {
		t.Fatalf("premier morceau : %d %v", code, rep)
	}
	recu := int64(1 << 20)
	// Mauvaise position : refusée, avec la bonne position en retour.
	if code, rep := c.morceau(id, 0, corps[:10]); code != 409 || int64(rep["recu"].(float64)) != recu {
		t.Fatalf("position fausse : %d %v", code, rep)
	}
	if code, rep := c.morceau(id, recu, corps[recu:]); code != 200 || rep["fini"] != true {
		t.Fatalf("fin : %d %v", code, rep)
	}
	b, _ := os.ReadFile(filepath.Join(d, "coupure.mp4"))
	if sha256.Sum256(b) != sha256.Sum256(corps) {
		t.Fatal("empreinte différente après reprise")
	}
	if code, rep := c.appel("GET", "api/envois/"+id, nil); code != 200 || rep["fini"] != true {
		t.Fatalf("état final %d %v", code, rep)
	}
}

func TestMorceauAbimeRefuseEtRetire(t *testing.T) {
	s, ts, d := nouveauTest(t)
	c := client{t, ts.URL + "/" + s.CodeTelephone() + "/"}
	corps := aleatoire(2 << 20)
	_, rep := c.creer("abime.mp4", int64(len(corps)), 1)
	id := rep["id"].(string)
	c.morceau(id, 0, corps[:1<<20])
	// Un morceau dont le contenu ne correspond pas au CRC annoncé (ce qu'a montré WebKit : un autre morceau envoyé).
	url := fmt.Sprintf("api/envois/%s?debut=%d&crc=%x", id, 1<<20, crc32.ChecksumIEEE(corps[1<<20:]))
	if code, _ := c.appel("PUT", url, bytes.NewReader(corps[:1<<20])); code != 422 {
		t.Fatalf("morceau abîmé : %d", code)
	}
	if _, rep := c.appel("GET", "api/envois/"+id, nil); int64(rep["recu"].(float64)) != 1<<20 {
		t.Fatalf("le morceau abîmé doit être retiré : %v", rep)
	}
	if code, _ := c.appel("PUT", fmt.Sprintf("api/envois/%s?debut=0", id), bytes.NewReader([]byte("x"))); code != 400 {
		t.Fatalf("sans CRC : %d", code)
	}
	c.morceau(id, 1<<20, corps[1<<20:])
	b, _ := os.ReadFile(filepath.Join(d, "abime.mp4"))
	if sha256.Sum256(b) != sha256.Sum256(corps) {
		t.Fatal("empreinte différente")
	}
}

func TestDisquePleinAnnonceAvantLEnvoi(t *testing.T) {
	s, ts, d := nouveauTest(t)
	s.cfg.TailleMax = 1 << 62
	libre := espaceLibre(d)
	if libre < 0 {
		t.Skip("espace libre inconnu sur ce système")
	}
	c := client{t, ts.URL + "/" + s.CodeTelephone() + "/"}
	if code, rep := c.creer("enorme.mov", libre, 0); code != 507 {
		t.Fatalf("fichier plus gros que l'espace libre : %d %v", code, rep)
	}
	if code, _ := c.creer("petit.mov", 10, 0); code != 201 {
		t.Fatalf("petit fichier : %d", code)
	}
	// Deux envois qui tiennent chacun mais pas ensemble : le second est refusé d'emblée.
	moitie := (libre - margeDisque) * 6 / 10
	if code, rep := c.creer("a.mov", moitie, 1); code != 201 {
		t.Fatalf("premier gros envoi : %d %v", code, rep)
	}
	if code, _ := c.creer("b.mov", moitie, 2); code != 507 {
		t.Fatalf("second gros envoi, ensemble trop gros : %d", code)
	}
}

func TestEnvoiRefuse(t *testing.T) {
	s, ts, d := nouveauTest(t)
	c := client{t, ts.URL + "/" + s.CodeTelephone() + "/"}
	if code, _ := c.creer("   ", 10, 0); code != 400 {
		t.Errorf("nom vide : %d", code)
	}
	if code, _ := c.creer("gros.mp4", 51<<20, 0); code != 413 {
		t.Errorf("trop gros : %d", code)
	}
	if code, _ := c.creer("vide.mp4", 0, 0); code != 413 {
		t.Errorf("vide : %d", code)
	}
	if code, _ := c.appel("POST", "api/envois", strings.NewReader("pas du json")); code != 400 {
		t.Errorf("json : %d", code)
	}
	if code, _ := c.morceau("inconnu", 0, []byte("x")); code != 404 {
		t.Errorf("id inconnu : %d", code)
	}
	_, rep := c.creer("../../evade.mp4", 4, 0)
	id := rep["id"].(string)
	if code, _ := c.morceau(id, 0, []byte("12345")); code != 400 {
		t.Errorf("dépasse la taille annoncée : %d", code)
	}
	c.morceau(id, 0, []byte("1234"))
	if _, err := os.Stat(filepath.Join(d, "evade.mp4")); err != nil {
		t.Error("le fichier doit atterrir dans le dossier, sous son seul nom")
	}
	faux := client{t, ts.URL + "/fauxcode/"}
	if code, _ := faux.creer("a.mp4", 1, 0); code != 404 {
		t.Errorf("faux code : %d", code)
	}
}

func TestDossierChangeDepuisLePC(t *testing.T) {
	s, ts, _ := nouveauTest(t)
	var enregistre string
	s.cfg.AuChangementDeDossier = func(d string) error { enregistre = d; return nil }
	pc := httptest.NewServer(nil)
	defer pc.Close()
	pc.Config.Handler = s.HandlerPC(strings.TrimPrefix(pc.URL, "http://"))
	cpc := client{t, pc.URL + "/" + s.CodePC() + "/"}

	if code, _ := cpc.appel("POST", "api/dossier", strings.NewReader(`{"dossier":"relatif/x"}`)); code != 400 {
		t.Fatalf("chemin relatif accepté : %d", code)
	}
	nouveau := filepath.Join(t.TempDir(), "Montage")
	b, _ := json.Marshal(map[string]string{"dossier": nouveau})
	if code, rep := cpc.appel("POST", "api/dossier", bytes.NewReader(b)); code != 200 || enregistre != nouveau {
		t.Fatalf("changement : %d %v %q", code, rep, enregistre)
	}
	c := client{t, ts.URL + "/" + s.CodeTelephone() + "/"}
	_, rep := c.creer("ici.jpg", 3, 0)
	id := rep["id"].(string)
	c.morceau(id, 0, []byte("ab"))
	_, etat := cpc.appel("GET", "api/etat", nil)
	if ec := etat["enCours"].([]any); len(ec) != 1 {
		t.Fatalf("en cours : %v", etat["enCours"])
	}
	c.morceau(id, 2, []byte("c"))
	if _, err := os.Stat(filepath.Join(nouveau, "ici.jpg")); err != nil {
		t.Fatal("le fichier doit arriver dans le nouveau dossier")
	}
}

// envoyerAvecEmpreinte envoie corps en un ou plusieurs morceaux, avec empreinte (hex) sur le dernier.
func envoyerAvecEmpreinte(t *testing.T, c client, nom string, corps []byte, morceau int, empreinte string) map[string]any {
	t.Helper()
	_, rep := c.creer(nom, int64(len(corps)), 1)
	id := rep["id"].(string)
	var fin map[string]any
	for debut := 0; debut < len(corps); debut += morceau {
		finM := min(debut+morceau, len(corps))
		url := fmt.Sprintf("api/envois/%s?debut=%d&crc=%x", id, debut, crc32.ChecksumIEEE(corps[debut:finM]))
		if finM == len(corps) && empreinte != "" {
			url += "&empreinte=" + empreinte
		}
		var code int
		code, fin = c.appel("PUT", url, bytes.NewReader(corps[debut:finM]))
		if code != 200 {
			t.Fatalf("morceau %d : %d %v", debut, code, fin)
		}
	}
	return fin
}

func hexSha(b []byte) string { s := sha256.Sum256(b); return fmt.Sprintf("%x", s[:]) }

func TestEmpreinteIdentique(t *testing.T) {
	s, ts, _ := nouveauTest(t)
	c := client{t, ts.URL + "/" + s.CodeTelephone() + "/"}
	corps := aleatoire(3<<20 + 5)
	fin := envoyerAvecEmpreinte(t, c, "verif.mp4", corps, 1<<20, hexSha(corps))
	if fin["verifie"] != "identique" {
		t.Fatalf("verdict %v", fin)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.recus[len(s.recus)-1].Verifie != "identique" {
		t.Fatal("l'état du PC doit montrer le verdict")
	}
}

func TestVerdictRedemandeApresReponsePerdue(t *testing.T) {
	s, ts, _ := nouveauTest(t)
	c := client{t, ts.URL + "/" + s.CodeTelephone() + "/"}
	corps := aleatoire(1 << 20)
	envoyerAvecEmpreinte(t, c, "perdu.mp4", corps, 1<<20, hexSha(corps))
	s.mu.Lock()
	var id string
	for k, e := range s.envois {
		if e.nom == "perdu.mp4" {
			id = k
		}
	}
	s.mu.Unlock()
	if _, rep := c.appel("GET", "api/envois/"+id, nil); rep["verifie"] != "identique" {
		t.Fatalf("l'état de l'envoi doit redonner le verdict : %v", rep)
	}
}

func TestEmpreinteDifferente(t *testing.T) {
	s, ts, d := nouveauTest(t)
	c := client{t, ts.URL + "/" + s.CodeTelephone() + "/"}
	corps := aleatoire(2 << 20)
	fin := envoyerAvecEmpreinte(t, c, "faux.mp4", corps, 1<<20, hexSha([]byte("autre chose")))
	if fin["verifie"] != "different" {
		t.Fatalf("verdict %v", fin)
	}
	if _, err := os.Stat(filepath.Join(d, "faux.mp4")); err != nil {
		t.Fatal("le fichier doit être gardé même si l'empreinte diffère")
	}
}

func TestPetitFichierUnSeulMorceau(t *testing.T) {
	s, ts, _ := nouveauTest(t)
	c := client{t, ts.URL + "/" + s.CodeTelephone() + "/"}
	corps := aleatoire(1024)
	if fin := envoyerAvecEmpreinte(t, c, "petit.jpg", corps, 16<<20, hexSha(corps)); fin["verifie"] != "identique" {
		t.Fatalf("verdict %v", fin)
	}
}

func TestSansEmpreinte(t *testing.T) {
	s, ts, _ := nouveauTest(t)
	c := client{t, ts.URL + "/" + s.CodeTelephone() + "/"}
	if fin := envoyerAvecEmpreinte(t, c, "ancien.mp4", aleatoire(1000), 1<<20, ""); fin["verifie"] != "" {
		t.Fatalf("sans empreinte, pas de verdict : %v", fin)
	}
}

func TestEmpreinteIllisible(t *testing.T) {
	s, ts, d := nouveauTest(t)
	c := client{t, ts.URL + "/" + s.CodeTelephone() + "/"}
	corps := []byte("12345")
	_, rep := c.creer("illisible.mp4", 5, 1)
	url := fmt.Sprintf("api/envois/%s?debut=0&crc=%x&empreinte=zz", rep["id"], crc32.ChecksumIEEE(corps))
	if code, _ := c.appel("PUT", url, bytes.NewReader(corps)); code != 400 {
		t.Fatalf("empreinte illisible : %d", code)
	}
	if _, err := os.Stat(filepath.Join(d, "illisible.mp4")); !os.IsNotExist(err) {
		t.Fatal("rien ne doit être écrit")
	}
}

// Pendant l'écriture d'un morceau, le POST et le 409 ne doivent annoncer que la position validée
// (fin du dernier morceau complet), jamais une position au milieu du morceau en cours.
func TestPositionAnnonceeToujoursAlignee(t *testing.T) {
	s, ts, _ := nouveauTest(t)
	c := client{t, ts.URL + "/" + s.CodeTelephone() + "/"}
	corps := aleatoire(3 << 20)
	_, rep := c.creer("aligne.mp4", int64(len(corps)), 7)
	id := rep["id"].(string)
	c.morceau(id, 0, corps[:1<<20])

	// Morceau 1-2 Mo envoyé à moitié, connexion gardée ouverte : écriture en cours.
	conn, err := net.Dial("tcp", strings.TrimPrefix(ts.URL, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	m := corps[1<<20 : 2<<20]
	fmt.Fprintf(conn, "PUT /%s/api/envois/%s?debut=%d&crc=%x HTTP/1.1\r\nHost: x\r\nContent-Length: %d\r\n\r\n",
		s.CodeTelephone(), id, 1<<20, crc32.ChecksumIEEE(m), len(m))
	conn.Write(m[:len(m)/2])
	time.Sleep(300 * time.Millisecond)

	if _, rep := c.creer("aligne.mp4", int64(len(corps)), 7); int64(rep["recu"].(float64)) != 1<<20 {
		t.Fatalf("POST pendant l'écriture : recu=%v, attendu %d", rep["recu"], 1<<20)
	}
	if code, rep := c.morceau(id, 1<<20, m); code != 409 || int64(rep["recu"].(float64)) != 1<<20 {
		t.Fatalf("409 pendant l'écriture : %d recu=%v, attendu %d", code, rep["recu"], 1<<20)
	}
}

func TestTousLesTypesRecusEtProgrammesSignales(t *testing.T) {
	s, ts, d := nouveauTest(t)
	c := client{t, ts.URL + "/" + s.CodeTelephone() + "/"}
	for _, nom := range []string{"devis.pdf", "outil.exe", "LISEZMOI"} {
		corps := aleatoire(1000)
		if fin := envoyerAvecEmpreinte(t, c, nom, corps, 1<<20, hexSha(corps)); fin["verifie"] != "identique" {
			t.Fatalf("%s : %v", nom, fin)
		}
		if b, err := os.ReadFile(filepath.Join(d, nom)); err != nil || !bytes.Equal(b, corps) {
			t.Fatalf("%s : fichier absent ou différent (%v)", nom, err)
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	programme := map[string]bool{}
	for _, r := range s.recus {
		programme[r.Nom] = r.Programme
	}
	if programme["devis.pdf"] || !programme["outil.exe"] || programme["LISEZMOI"] {
		t.Fatalf("programmes signalés : %v", programme)
	}
	if runtime.GOOS == "windows" {
		if b, err := os.ReadFile(filepath.Join(d, "outil.exe") + ":Zone.Identifier"); err != nil || !strings.Contains(string(b), "ZoneId=3") {
			t.Fatalf("le fichier reçu doit porter la marque « venu d'ailleurs » de Windows : %q %v", b, err)
		}
	}
}
