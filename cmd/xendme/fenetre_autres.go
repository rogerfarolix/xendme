//go:build !windows

package main

// Pas de fenêtre native hors Windows en 1.1 : la page s'ouvre dans le navigateur.
func ouvrirFenetre(url, titre string) error { return errPasDeFenetre }
func fermerFenetre()                        {}
func sansConsole() bool                     { return false }
func alerte(titre, message string)          {}
func information(titre, message string)     {}
func webview2Disponible() bool              { return false }
