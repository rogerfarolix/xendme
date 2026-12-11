// Package session gère les codes secrets d'une session XendMe.
// Un code n'existe qu'en mémoire : il disparaît quand on ferme XendMe.
package session

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
)

// Nouveau renvoie un code aléatoire de 128 bits, utilisable tel quel dans une URL.
func Nouveau() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic("xendme : générateur aléatoire indisponible : " + err.Error())
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

// Egal compare deux codes en temps constant, pour ne rien révéler par la durée de la réponse.
func Egal(attendu, recu string) bool {
	return subtle.ConstantTimeCompare([]byte(attendu), []byte(recu)) == 1
}
