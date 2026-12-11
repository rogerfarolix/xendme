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

// Extensions acceptées : vidéos et photos seulement. Rien d'exécutable.
var extensions = map[string]bool{
	".mov": true, ".mp4": true, ".m4v": true, ".3gp": true, ".3g2": true, ".mkv": true, ".webm": true,
	".avi": true, ".hevc": true, ".mts": true, ".m2ts": true, ".ts": true,
	".jpg": true, ".jpeg": true, ".png": true, ".heic": true, ".heif": true, ".gif": true, ".webp": true,
	".dng": true, ".avif": true, ".tif": true, ".tiff": true,
}

// ErrType signale un fichier qui n'est ni une vidéo ni une photo.
var ErrType = errors.New("type de fichier refusé : vidéos et photos seulement")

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
// remplace les caractères douteux et refuse les types non autorisés.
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
	ext := filepath.Ext(nom)
	if !extensions[strings.ToLower(ext)] {
		return "", ErrType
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
