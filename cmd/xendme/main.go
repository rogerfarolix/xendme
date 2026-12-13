// XendMe : envoyer des vidéos du téléphone au PC (et l'inverse) par le Wi-Fi local, sans compte.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"github.com/rogerfarolix/xendme/internal/majour"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"sync"
	"syscall"
	"time"

	"github.com/rogerfarolix/xendme/internal/fichiers"
	"github.com/rogerfarolix/xendme/internal/reglages"
	"github.com/rogerfarolix/xendme/internal/reseau"
	"github.com/rogerfarolix/xendme/internal/serveur"
)

// version est fixée à la compilation (-ldflags "-X main.version=1.0.0").
var version = "dev"

func main() {
	dossier := flag.String("dossier", "", "dossier où arrivent les fichiers (Vidéos\\XendMe par défaut)")
	port := flag.Int("port", 8790, "port pour le téléphone (un autre est choisi s'il est pris)")
	ipForcee := flag.String("ip", "", "adresse IP locale à utiliser (détectée sinon)")
	sansNav := flag.Bool("sans-navigateur", false, "n'ouvrir ni fenêtre ni navigateur (tests)")
	afficherVersion := flag.Bool("version", false, "afficher la version et quitter")
	flag.Parse()
	if *afficherVersion {
		fmt.Println("XendMe", version)
		return
	}
	log.SetFlags(log.Ltime)
	if sansConsole() {
		journalDansFichier()
	}

	var ip net.IP
	if *ipForcee != "" {
		ip = net.ParseIP(*ipForcee).To4()
		// Jamais 0.0.0.0 ni une adresse publique : XendMe ne doit être joignable que du réseau local.
		if ip == nil || !(reseau.Privee(ip) || ip.IsLoopback()) {
			fatal(fmt.Errorf("adresse %q refusée : donne une adresse IPv4 du réseau local (192.168..., 10..., 172.16-31...)", *ipForcee))
		}
	} else {
		var err error
		if ip, err = reseau.IPLocale(); err != nil {
			fatal(err)
		}
	}

	cheminReglages, errReglages := reglages.Chemin()
	r := reglages.Charger(cheminReglages)
	if *dossier == "" {
		*dossier = r.Dossier
	}
	if *dossier == "" {
		*dossier = fichiers.DossierParDefaut()
	}
	// Les deux réglages peuvent changer en même temps depuis la page du PC : un seul enregistrement à la fois.
	var muReglages sync.Mutex
	enregistrer := func(modifier func(*reglages.Reglages)) error {
		muReglages.Lock()
		defer muReglages.Unlock()
		if errReglages != nil {
			return errReglages
		}
		modifier(&r)
		return reglages.Enregistrer(cheminReglages, r)
	}

	var s *serveur.Serveur
	s, err := serveur.Nouveau(serveur.Config{
		Dossier: *dossier, Version: version, VerifierMiseAJour: !r.SansMiseAJour,
		AuChangementDeDossier: func(d string) error {
			return enregistrer(func(r *reglages.Reglages) { r.Dossier = d })
		},
		AuChangementMiseAJour: func(actif bool) error {
			err := enregistrer(func(r *reglages.Reglages) { r.SansMiseAJour = !actif })
			if err == nil && actif {
				go chercherMiseAJour(s)
			}
			return err
		},
	})
	if err != nil {
		fatal(err)
	}
	defer s.Fermer()

	// Le téléphone : seulement sur l'adresse du réseau local, jamais sur toutes les interfaces.
	lTel, err := net.Listen("tcp4", net.JoinHostPort(ip.String(), strconv.Itoa(*port)))
	if err != nil {
		lTel, err = net.Listen("tcp4", net.JoinHostPort(ip.String(), "0"))
		if err != nil {
			fatal(err)
		}
	}
	urlTel := fmt.Sprintf("http://%s/%s/", lTel.Addr(), s.CodeTelephone())
	s.DefinirURLTelephone(urlTel)

	// La page du PC : seulement sur 127.0.0.1, invisible depuis le réseau.
	lPC, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		fatal(err)
	}
	hotePC := lPC.Addr().String()
	urlPC := fmt.Sprintf("http://%s/%s/", hotePC, s.CodePC())

	srvTel := nouveauServeurHTTP(s.HandlerTelephone())
	srvPC := nouveauServeurHTTP(s.HandlerPC(hotePC))
	go servir(srvTel, lTel)
	go servir(srvPC, lPC)

	if !r.SansMiseAJour {
		go chercherMiseAJour(s)
	}

	fmt.Println("XendMe", version, "est prêt.")
	fmt.Println("  Page du PC   :", urlPC)
	fmt.Println("  Téléphone    :", urlTel)
	fmt.Println("  Dossier      :", *dossier)
	fmt.Println("Ferme XendMe (ou Ctrl+C) pour arrêter : le lien du téléphone ne marchera plus.")

	base, arreter := context.WithCancel(context.Background())
	defer arreter()
	arret, finSignaux := signal.NotifyContext(base, os.Interrupt, syscall.SIGTERM)
	defer finSignaux()
	// Sans console (application fenêtrée) ni fenêtre, il faut un moyen visible d'arrêter XendMe.
	ouvrirNavigateur := func() {
		ouvrir(urlPC)
		if sansConsole() {
			go func() {
				information("XendMe", "XendMe est ouvert dans ton navigateur.\n\nClique sur OK pour arrêter XendMe : le lien du téléphone ne marchera plus.")
				arreter()
			}()
		}
	}
	switch choisirAffichage(runtime.GOOS, os.Getenv("XENDME_SANS_FENETRE") != "", *sansNav, webview2Disponible()) {
	case enFenetre:
		go func() { <-arret.Done(); fermerFenetre() }()
		if err := ouvrirFenetre(urlPC, "XendMe"); err == nil {
			break // fenêtre fermée : on arrête
		} else {
			log.Println("fenêtre indisponible, ouverture dans le navigateur :", err)
		}
		ouvrirNavigateur()
		<-arret.Done()
	case enNavigateur:
		ouvrirNavigateur()
		<-arret.Done()
	default:
		<-arret.Done()
	}

	ctx, annuler := context.WithTimeout(context.Background(), 2*time.Second)
	defer annuler()
	srvTel.Shutdown(ctx)
	srvPC.Shutdown(ctx)
}

// journalDansFichier : sans console (application fenêtrée), les messages vont dans un fichier.
func journalDansFichier() {
	d, err := os.UserConfigDir()
	if err != nil {
		return
	}
	d = filepath.Join(d, "XendMe")
	if os.MkdirAll(d, 0o755) != nil {
		return
	}
	f, err := os.OpenFile(filepath.Join(d, "xendme.log"), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return
	}
	os.Stdout, os.Stderr = f, f
	log.SetOutput(f)
}

func nouveauServeurHTTP(h http.Handler) *http.Server {
	// Pas de ReadTimeout global : un envoi de plusieurs Go dure des minutes.
	return &http.Server{Handler: h, ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute}
}

func servir(srv *http.Server, l net.Listener) {
	if err := srv.Serve(l); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Println(err)
	}
}

func ouvrir(url string) {
	var c *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		c = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		c = exec.Command("open", url)
	default:
		c = exec.Command("xdg-open", url)
	}
	if err := c.Start(); err != nil {
		fmt.Println("Ouvre ce lien dans ton navigateur :", url)
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "XendMe n'a pas pu démarrer :", err)
	if sansConsole() {
		alerte("XendMe", "XendMe n'a pas pu démarrer : "+err.Error())
	} else if runtime.GOOS == "windows" {
		fmt.Fprintln(os.Stderr, "Appuie sur Entrée pour fermer.")
		fmt.Scanln()
	}
	os.Exit(1)
}

// chercherMiseAJour demande au site s'il existe une version plus récente et l'annonce sur la page du PC.
// Une seule requête, sans rien envoyer sur l'utilisateur ; un échec (pas d'Internet...) est silencieux.
// Les compilations locales (« dev », « 1.2.0-test ») ne vérifient rien.
func chercherMiseAJour(s *serveur.Serveur) {
	if !majour.EstPublication(version) {
		return
	}
	ctx, annuler := context.WithTimeout(context.Background(), 15*time.Second)
	defer annuler()
	v, err := majour.Verifier(ctx, &http.Client{Timeout: 15 * time.Second}, majour.Adresse, version)
	if err != nil {
		log.Printf("vérification des mises à jour impossible : %v", err)
		return
	}
	if v != "" {
		log.Printf("nouvelle version disponible : %s", v)
		s.AnnoncerMiseAJour(v)
	}
}
