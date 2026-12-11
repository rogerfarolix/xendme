// Package web embarque les pages du PC et du téléphone dans l'exécutable.
package web

import "embed"

//go:embed *.html *.css *.js i18n/*.json
var Fichiers embed.FS
