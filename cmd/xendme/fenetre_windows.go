package main

import (
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"syscall"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"
)

// La fenêtre doit vivre sur le fil d'exécution principal.
func init() { runtime.LockOSThread() }

var (
	fenetreMu     sync.Mutex
	fenetreActive webview2.WebView
)

// ouvrirFenetre affiche url dans une fenêtre XendMe et bloque jusqu'à sa fermeture.
func ouvrirFenetre(url, titre string) error {
	cache, err := os.UserCacheDir()
	if err != nil {
		cache = os.TempDir()
	}
	w := webview2.NewWithOptions(webview2.WebViewOptions{
		AutoFocus: true,
		// Sans ce dossier, WebView2 écrirait ses données à côté de l'exécutable (souvent Téléchargements).
		DataPath: filepath.Join(cache, "XendMe", "WebView2"),
		WindowOptions: webview2.WindowOptions{
			Title: titre, Width: 1180, Height: 820, IconId: 1, Center: true,
		},
	})
	if w == nil {
		return errPasDeFenetre
	}
	fenetreMu.Lock()
	fenetreActive = w
	fenetreMu.Unlock()
	w.SetSize(760, 560, webview2.HintMin)
	w.Navigate(url)
	w.Run()
	fenetreMu.Lock()
	fenetreActive = nil
	fenetreMu.Unlock()
	return nil
}

// fermerFenetre ferme la fenêtre depuis un autre fil (Ctrl+C, arrêt du système).
func fermerFenetre() {
	fenetreMu.Lock()
	defer fenetreMu.Unlock()
	if w := fenetreActive; w != nil {
		w.Dispatch(w.Terminate)
	}
}

var (
	kernel32        = syscall.NewLazyDLL("kernel32.dll")
	procConsole     = kernel32.NewProc("GetConsoleWindow")
	procMessageBoxW = syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW")
)

// sansConsole est vrai quand XendMe est lancé en application fenêtrée (pas de fenêtre noire).
func sansConsole() bool {
	h, _, _ := procConsole.Call()
	return h == 0
}

// alerte montre un message d'erreur dans une boîte de dialogue Windows.
func alerte(titre, message string) {
	t, _ := syscall.UTF16PtrFromString(titre)
	m, _ := syscall.UTF16PtrFromString(message)
	procMessageBoxW.Call(0, uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(t)), 0x10)
}
