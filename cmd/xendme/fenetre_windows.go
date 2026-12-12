package main

import (
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"syscall"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"
	"github.com/jchv/go-webview2/webviewloader"
)

// La fenêtre doit vivre sur le fil d'exécution principal.
func init() { runtime.LockOSThread() }

var (
	fenetreMu     sync.Mutex
	fenetreActive webview2.WebView
)

// dossierWebView2 : données de WebView2, dans le cache de l'utilisateur (jamais à côté de l'exécutable).
func dossierWebView2() string {
	cache, err := os.UserCacheDir()
	if err != nil {
		cache = os.TempDir()
	}
	return filepath.Join(cache, "XendMe", "WebView2")
}

// webview2Disponible vérifie, avant de créer la moindre fenêtre, que le moteur WebView2 est installé et que
// son dossier de données est inscriptible. Sinon XendMe ouvre le navigateur.
func webview2Disponible() bool {
	if v, err := webviewloader.GetInstalledVersion(); err != nil || v == "" {
		return false
	}
	d := dossierWebView2()
	if os.MkdirAll(d, 0o755) != nil {
		return false
	}
	f, err := os.CreateTemp(d, "essai-*")
	if err != nil {
		return false
	}
	f.Close()
	os.Remove(f.Name())
	return true
}

// ouvrirFenetre affiche url dans une fenêtre XendMe et bloque jusqu'à sa fermeture.
func ouvrirFenetre(url, titre string) error {
	w := webview2.NewWithOptions(webview2.WebViewOptions{
		AutoFocus: true,
		// Sans ce dossier, WebView2 écrirait ses données à côté de l'exécutable (souvent Téléchargements).
		DataPath: dossierWebView2(),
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
func alerte(titre, message string) { boite(titre, message, 0x10) } // MB_ICONERROR

// information montre un message et bloque jusqu'à ce que l'utilisateur clique sur OK.
func information(titre, message string) { boite(titre, message, 0x40|0x40000) } // MB_ICONINFORMATION | MB_TOPMOST

func boite(titre, message string, style uintptr) {
	t, _ := syscall.UTF16PtrFromString(titre)
	m, _ := syscall.UTF16PtrFromString(message)
	procMessageBoxW.Call(0, uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(t)), style)
}
