package fichiers

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNomSur(t *testing.T) {
	cas := map[string]string{
		"IMG_0001.MOV":               "IMG_0001.MOV",
		"../../Windows/system32.mov": "system32.mov",
		`..\..\boot.mp4`:             "boot.mp4",
		"/etc/passwd.jpg":            "passwd.jpg",
		`C:\Users\x\vacances.heic`:   "vacances.heic",
		"été à Abidjan.mp4":          "été à Abidjan.mp4",
		"a<b>c:d|e?f*.png":           "a_b_c_d_e_f_.png",
		"..mov":                      "fichier.mov",
		"CON.mp4":                    "fichier.mp4",
		"lpt1.jpg":                   "fichier.jpg",
		"NUL.x.mp4":                  "fichier.mp4",
		"com0.mov":                   "fichier.mov",
		"aux .tar.png":               "fichier.png",
		"console.mp4":                "console.mp4",
		"  clip .mp4 ":               "clip.mp4",
		"nul\x00.mov":                "nul_.mov",
	}
	for entree, attendu := range cas {
		got, err := NomSur(entree)
		if err != nil || got != attendu {
			t.Errorf("NomSur(%q) = %q, %v ; attendu %q", entree, got, err, attendu)
		}
	}
}

func TestNomSurAccepteTousLesTypes(t *testing.T) {
	cas := map[string]string{
		"rapport.pdf":        "rapport.pdf",
		"notes.txt":          "notes.txt",
		"archive.zip":        "archive.zip",
		"musique.mp3":        "musique.mp3",
		"setup.exe":          "setup.exe",
		"page.html":          "page.html",
		"LISEZMOI":           "LISEZMOI",
		"../../a.mp4.exe":    "a.mp4.exe",
		"CON":                "fichier",
		"nul.tar.gz":         "fichier.gz",
		"  devis 2026.docx ": "devis 2026.docx",
	}
	for entree, attendu := range cas {
		got, err := NomSur(entree)
		if err != nil || got != attendu {
			t.Errorf("NomSur(%q) = %q, %v ; attendu %q", entree, got, err, attendu)
		}
	}
}

func TestNomSurRefuseLeNomVide(t *testing.T) {
	for _, n := range []string{"", "   ", "..", "/", `C:\`} {
		if _, err := NomSur(n); err != ErrNom {
			t.Errorf("NomSur(%q) devrait être refusé, err = %v", n, err)
		}
	}
}

func TestEstProgramme(t *testing.T) {
	for nom, attendu := range map[string]bool{
		"setup.EXE": true, "outil.msi": true, "script.ps1": true, "lance.bat": true, "x.cmd": true,
		"app.apk": true, "raccourci.lnk": true, "lanceur.desktop": true, "macro.vbs": true, "a.js": true, "install.sh": true,
		"photo.jpg": false, "devis.pdf": false, "clip.MOV": false, "notes.txt": false, "LISEZMOI": false,
	} {
		if got := EstProgramme(nom); got != attendu {
			t.Errorf("EstProgramme(%q) = %v ; attendu %v", nom, got, attendu)
		}
	}
}

func TestNomSurLongueur(t *testing.T) {
	long := make([]rune, 500)
	for i := range long {
		long[i] = 'é'
	}
	got, err := NomSur(string(long) + ".mp4")
	if err != nil || len([]rune(got)) != longueurMax+4 {
		t.Fatalf("longueur %d, err %v", len([]rune(got)), err)
	}
}

func TestCreerUniqueNEcraseRien(t *testing.T) {
	d := t.TempDir()
	noms := []string{}
	for i := 0; i < 3; i++ {
		f, err := CreerUnique(d, "clip.mp4")
		if err != nil {
			t.Fatal(err)
		}
		f.WriteString("contenu")
		f.Close()
		noms = append(noms, filepath.Base(f.Name()))
	}
	attendus := []string{"clip.mp4", "clip_1.mp4", "clip_2.mp4"}
	for i := range attendus {
		if noms[i] != attendus[i] {
			t.Fatalf("noms %v, attendu %v", noms, attendus)
		}
	}
	src := filepath.Join(d, "tmp.part")
	os.WriteFile(src, []byte("x"), 0o644)
	dest, err := DeplacerUnique(src, d, "clip.mp4")
	if err != nil || filepath.Base(dest) != "clip_3.mp4" {
		t.Fatalf("DeplacerUnique = %s, %v", dest, err)
	}
	if b, _ := os.ReadFile(filepath.Join(d, "clip.mp4")); string(b) != "contenu" {
		t.Fatal("le premier fichier a été écrasé")
	}
}
