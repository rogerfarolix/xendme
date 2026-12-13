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

// ouvrirLien ouvre une adresse web dans le navigateur par défaut du système (variable pour les tests).
var ouvrirLien = func(u string) error {
	switch runtime.GOOS {
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", u).Start()
	case "darwin":
		return exec.Command("open", u).Start()
	default:
		return exec.Command("xdg-open", u).Start()
	}
}
