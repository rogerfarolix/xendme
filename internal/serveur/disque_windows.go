package serveur

import (
	"errors"
	"syscall"
	"unsafe"
)

// disquePlein reconnaît l'erreur « disque plein » de Windows (ERROR_DISK_FULL, ERROR_HANDLE_DISK_FULL).
func disquePlein(err error) bool {
	return errors.Is(err, syscall.Errno(112)) || errors.Is(err, syscall.Errno(39))
}

var procEspaceLibre = syscall.NewLazyDLL("kernel32.dll").NewProc("GetDiskFreeSpaceExW")

// espaceLibre renvoie les octets disponibles pour l'utilisateur dans dossier (-1 si inconnu).
func espaceLibre(dossier string) int64 {
	p, err := syscall.UTF16PtrFromString(dossier)
	if err != nil {
		return -1
	}
	var libre uint64
	if r, _, _ := procEspaceLibre.Call(uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(&libre)), 0, 0); r == 0 {
		return -1
	}
	return int64(libre)
}
