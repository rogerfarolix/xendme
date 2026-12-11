package serveur

import "syscall"

// cacher masque le dossier des envois en cours dans l'Explorateur.
func cacher(chemin string) {
	p, err := syscall.UTF16PtrFromString(chemin)
	if err == nil {
		syscall.SetFileAttributes(p, syscall.FILE_ATTRIBUTE_HIDDEN)
	}
}
