//go:build !windows

package serveur

import (
	"errors"
	"syscall"
)

// processusVivant dit si le processus pid tourne encore.
func processusVivant(pid int) bool {
	err := syscall.Kill(pid, 0)
	return err == nil || errors.Is(err, syscall.EPERM)
}
