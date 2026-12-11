package fichiers

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// DossierParDefaut renvoie le dossier Vidéos de l'utilisateur, suivi de « XendMe ».
func DossierParDefaut() string {
	maison, err := os.UserHomeDir()
	if err != nil {
		maison = "."
	}
	videos := filepath.Join(maison, "Videos")
	if runtime.GOOS == "linux" {
		if out, err := exec.Command("xdg-user-dir", "VIDEOS").Output(); err == nil {
			if d := strings.TrimSpace(string(out)); d != "" && d != maison {
				videos = d
			}
		}
	}
	return filepath.Join(videos, "XendMe")
}
