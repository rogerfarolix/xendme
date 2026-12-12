package fichiers

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestMarquerVenuDAilleurs(t *testing.T) {
	f := filepath.Join(t.TempDir(), "outil.exe")
	if err := os.WriteFile(f, []byte("MZ"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := MarquerVenuDAilleurs(f); err != nil {
		t.Fatalf("marque : %v", err)
	}
	if runtime.GOOS != "windows" {
		return // seule Windows lit cette marque ; ailleurs, rien à faire et pas d'erreur
	}
	b, err := os.ReadFile(f + ":Zone.Identifier")
	if err != nil || !strings.Contains(string(b), "ZoneId=3") {
		t.Fatalf("marque absente : %q %v", b, err)
	}
	if c, _ := os.ReadFile(f); string(c) != "MZ" {
		t.Fatal("le contenu du fichier ne doit pas changer")
	}
}
