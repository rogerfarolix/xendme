package main

import "errors"

// affichage dit comment montrer la page du PC.
type affichage int

const (
	sansAffichage affichage = iota // -sans-navigateur : rien n'est ouvert (tests, serveur)
	enNavigateur                   // onglet du navigateur par défaut
	enFenetre                      // fenêtre XendMe (WebView2, Windows seulement)
)

// errPasDeFenetre : pas de fenêtre native possible (autre système, WebView2 absent).
var errPasDeFenetre = errors.New("fenêtre native indisponible")

// choisirAffichage : fenêtre sous Windows quand WebView2 est installé, sauf si XENDME_SANS_FENETRE est posée ;
// navigateur sinon.
func choisirAffichage(goos string, sansFenetre, sansNav, webview2 bool) affichage {
	switch {
	case sansNav:
		return sansAffichage
	case goos == "windows" && webview2 && !sansFenetre:
		return enFenetre
	default:
		return enNavigateur
	}
}
