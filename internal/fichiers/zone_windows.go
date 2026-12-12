package fichiers

import "os"

// MarquerVenuDAilleurs pose sur le fichier la marque « téléchargé depuis Internet » de Windows
// (flux Zone.Identifier, zone 3). Windows affiche alors son avertissement avant d'ouvrir un programme
// reçu, comme pour un fichier téléchargé avec un navigateur. Le contenu du fichier ne change pas.
func MarquerVenuDAilleurs(chemin string) error {
	return os.WriteFile(chemin+":Zone.Identifier", []byte("[ZoneTransfer]\r\nZoneId=3\r\n"), 0o644)
}
