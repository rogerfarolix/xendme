package serveur

import (
	"os/exec"
	"runtime"
)

// ouvrirDansExplorateur montre un dossier dans l'explorateur de fichiers du système.
func ouvrirDansExplorateur(dossier string) error {
	switch runtime.GOOS {
	case "windows":
		return exec.Command("explorer.exe", dossier).Start()
	case "darwin":
		return exec.Command("open", dossier).Start()
	default:
		return exec.Command("xdg-open", dossier).Start()
	}
}
