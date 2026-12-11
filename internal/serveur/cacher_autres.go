//go:build !windows

package serveur

// cacher n'a rien à faire : le point au début du nom suffit à masquer le dossier.
func cacher(string) {}
