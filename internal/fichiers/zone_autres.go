//go:build !windows

package fichiers

// MarquerVenuDAilleurs ne fait rien hors de Windows : seule Windows lit cette marque.
func MarquerVenuDAilleurs(chemin string) error { return nil }
