//go:build !windows

package serveur

import (
	"errors"
	"syscall"
)

// disquePlein reconnaît l'erreur « plus de place sur le périphérique ».
func disquePlein(err error) bool { return errors.Is(err, syscall.ENOSPC) }
