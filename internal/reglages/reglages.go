// Package reglages garde les choix de l'utilisateur d'une session à l'autre (dossier de réception,
// vérification des mises à jour).
// Le fichier vit dans le dossier de configuration du système, jamais ailleurs.
package reglages

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Reglages est ce qui est enregistré sur le disque.
type Reglages struct {
	Dossier string `json:"dossier,omitempty"`
	// SansMiseAJour coupe la vérification des mises à jour au démarrage (active par défaut).
	SansMiseAJour bool `json:"sansMiseAJour,omitempty"`
}

// Chemin renvoie l'emplacement du fichier de réglages.
func Chemin() (string, error) {
	d, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "XendMe", "reglages.json"), nil
}

// Charger lit les réglages ; un fichier absent ou illisible donne des réglages vides.
func Charger(chemin string) Reglages {
	var r Reglages
	if b, err := os.ReadFile(chemin); err == nil {
		json.Unmarshal(b, &r)
	}
	return r
}

// Enregistrer écrit les réglages (écriture dans un fichier temporaire puis renommage).
func Enregistrer(chemin string, r Reglages) error {
	if err := os.MkdirAll(filepath.Dir(chemin), 0o755); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(r, "", "  ")
	tmp := chemin + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, chemin)
}
