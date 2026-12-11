// Package web embarque les pages du PC et du téléphone dans l'exécutable.
package web

import "embed"

//go:embed *.html *.css *.js *.svg i18n/*.json police/*.woff2
var Fichiers embed.FS
