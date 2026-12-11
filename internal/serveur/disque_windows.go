package serveur

import (
	"errors"
	"syscall"
)

// disquePlein reconnaît l'erreur « disque plein » de Windows (ERROR_DISK_FULL, ERROR_HANDLE_DISK_FULL).
func disquePlein(err error) bool {
	return errors.Is(err, syscall.Errno(112)) || errors.Is(err, syscall.Errno(39))
}
