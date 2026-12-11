//go:build !windows

package serveur

import (
	"errors"
	"syscall"
)

// disquePlein reconnaît l'erreur « plus de place sur le périphérique ».
func disquePlein(err error) bool { return errors.Is(err, syscall.ENOSPC) }

// espaceLibre renvoie les octets disponibles pour l'utilisateur dans dossier (-1 si inconnu).
func espaceLibre(dossier string) int64 {
	var st syscall.Statfs_t
	if err := syscall.Statfs(dossier, &st); err != nil {
		return -1
	}
	return int64(st.Bavail) * int64(st.Bsize)
}
