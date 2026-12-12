// Package fichiers assainit les noms de fichiers reçus et choisit où les écrire.
package fichiers

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

// ErrNom signale un nom de fichier vide une fois nettoyé.
var ErrNom = errors.New("nom de fichier vide ou illisible")

// Extensions des programmes et scripts qu'un double-clic exécute (Windows, macOS, Linux, Android).
// Ils sont acceptés, mais signalés au PC, qui avertit avant qu'on les ouvre.
var programmes = map[string]bool{
	".exe": true, ".msi": true, ".msix": true, ".appx": true, ".bat": true, ".cmd": true, ".com": true,
	".scr": true, ".pif": true, ".cpl": true, ".ps1": true, ".psm1": true, ".vbs": true, ".vbe": true,
	".js": true, ".jse": true, ".wsf": true, ".wsh": true, ".hta": true, ".lnk": true, ".reg": true,
	".jar": true, ".apk": true, ".sh": true, ".app": true, ".dmg": true, ".pkg": true, ".deb": true,
	".rpm": true, ".run": true, ".appimage": true, ".desktop": true, ".dll": true, ".sys": true, ".iso": true, ".img": true,
}

// EstProgramme dit si un fichier de ce nom s'exécute quand on l'ouvre.
func EstProgramme(nom string) bool {
	return programmes[strings.ToLower(filepath.Ext(nom))]
}

// Noms réservés par Windows, interdits même avec une extension.
var reserves = map[string]bool{"CON": true, "PRN": true, "AUX": true, "NUL": true}

func init() {
	for i := 0; i <= 9; i++ {
		reserves[fmt.Sprintf("COM%d", i)] = true
		reserves[fmt.Sprintf("LPT%d", i)] = true
	}
}

const longueurMax = 180

// NomSur ne garde que le dernier élément du nom (ni dossier, ni "..", ni chemin absolu),
// remplace les caractères douteux et évite les noms réservés par Windows. Tous les types sont acceptés.
func NomSur(nom string) (string, error) {
	nom = strings.ReplaceAll(nom, "\\", "/")
	if i := strings.LastIndex(nom, "/"); i >= 0 {
		nom = nom[i+1:]
	}
	var b strings.Builder
	for _, r := range nom {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '.' || r == '-' || r == '_' || r == ' ' || r == '(' || r == ')':
			b.WriteRune(r)
		default:
			b.WriteRune('_')
		}
	}
	nom = strings.TrimRight(b.String(), " .")
	if strings.TrimSpace(nom) == "" {
		return "", ErrNom
	}
	ext := filepath.Ext(nom)
	if ext == nom {
		ext = "" // « .bashrc » : un nom qui commence par un point n'a pas d'extension
	}
	base := strings.TrimSuffix(nom, ext)
	base = strings.Trim(base, " .")
	// Windows traite « NUL.x » comme le périphérique NUL : on regarde la partie avant le premier point.
	avantPoint, _, _ := strings.Cut(base, ".")
	if base == "" || reserves[strings.ToUpper(strings.TrimSpace(avantPoint))] {
		base = "fichier"
	}
	if r := []rune(base); len(r) > longueurMax {
		base = string(r[:longueurMax])
	}
	return base + ext, nil
}

// CreerUnique crée dans dossier un fichier nouveau nommé nom, ou nom_1, nom_2...
// si le nom est pris. La création est exclusive : deux envois ne s'écrasent jamais.
func CreerUnique(dossier, nom string) (*os.File, error) {
	ext := filepath.Ext(nom)
	base := strings.TrimSuffix(nom, ext)
	for i := 0; i < 10000; i++ {
		essai := nom
		if i > 0 {
			essai = fmt.Sprintf("%s_%d%s", base, i, ext)
		}
		f, err := os.OpenFile(filepath.Join(dossier, essai), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if err == nil {
			return f, nil
		}
		if !errors.Is(err, os.ErrExist) {
			return nil, err
		}
	}
	return nil, errors.New("trop de fichiers du même nom")
}

// DeplacerUnique renomme src dans dossier sous le nom nom (ou nom_1...) sans rien écraser.
// Renvoie le chemin final.
func DeplacerUnique(src, dossier, nom string) (string, error) {
	f, err := CreerUnique(dossier, nom)
	if err != nil {
		return "", err
	}
	dest := f.Name()
	f.Close()
	if err := os.Rename(src, dest); err != nil {
		os.Remove(dest)
		return "", err
	}
	return dest, nil
}
