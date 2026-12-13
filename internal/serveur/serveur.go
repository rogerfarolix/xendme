// Package serveur sert la page du téléphone (sur le réseau local, derrière le code du QR code)
// et la page du PC (sur 127.0.0.1 seulement, derrière un second code).
package serveur

import (
	"encoding/json"
	"fmt"
	"github.com/rogerfarolix/xendme/internal/majour"
	"io"
	"io/fs"
	"log"
	"mime"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/rogerfarolix/xendme/internal/session"
	"github.com/rogerfarolix/xendme/web"
)

// Config regroupe les réglages d'une session.
type Config struct {
	Dossier   string // où arrivent les fichiers
	TailleMax int64  // taille maximale d'un fichier, en octets
	// AuChangementDeDossier est appelé quand on choisit un autre dossier depuis la page du PC
	// (pour l'enregistrer). Peut être nil.
	AuChangementDeDossier func(string) error
	// Version de XendMe, affichée sur la page du PC.
	Version string
	// VerifierMiseAJour : la vérification des mises à jour au démarrage est active.
	VerifierMiseAJour bool
	// AuChangementMiseAJour est appelé quand on coche ou décoche la vérification sur la page du PC
	// (pour l'enregistrer, et vérifier tout de suite si on vient de l'activer). Peut être nil.
	AuChangementMiseAJour func(bool) error
}

// Recu décrit un fichier arrivé sur le PC.
type Recu struct {
	Nom    string    `json:"nom"`
	Taille int64     `json:"taille"`
	Quand  time.Time `json:"quand"`
	// Verifie : "identique" ou "different" si le téléphone a donné l'empreinte SHA-256, "" sinon.
	Verifie string `json:"verifie"`
	// Programme : le fichier s'exécute quand on l'ouvre (.exe, .bat, .apk...). Le PC avertit.
	Programme bool `json:"programme"`
}

// Serveur porte l'état d'une session XendMe. Tout est en mémoire : fermer XendMe efface tout.
type Serveur struct {
	cfg     Config
	codeTel string
	codePC  string
	urlTel  string

	mu       sync.Mutex
	dossier  string
	recus    []Recu
	envois   map[string]*envoi
	parCle   map[string]*envoi
	partiels map[string]bool // dossiers d'envois inachevés à effacer en fermant
	partages map[string]*Partage
	temp     string // dossier des fichiers déposés sur le PC pour le téléphone

	instance string // pid-aléatoire : sous-dossier des envois inachevés propre à cette instance

	contact atomic.Int64 // dernière requête du téléphone (Unix ms), pour afficher « Téléphone connecté »

	miseAJour string // version plus récente annoncée par le site, "" si aucune (protégée par mu)
	verifier  bool   // vérification des mises à jour active (protégée par mu)
}

// Nouveau prépare une session avec deux codes neufs.
func Nouveau(cfg Config) (*Serveur, error) {
	if cfg.TailleMax <= 0 {
		cfg.TailleMax = 64 << 30
	}
	if err := os.MkdirAll(cfg.Dossier, 0o755); err != nil {
		return nil, err
	}
	s := &Serveur{
		cfg: cfg, codeTel: session.Nouveau(), codePC: session.Nouveau(), dossier: cfg.Dossier,
		envois: map[string]*envoi{}, parCle: map[string]*envoi{}, partiels: map[string]bool{},
		partages: map[string]*Partage{}, verifier: cfg.VerifierMiseAJour,
	}
	s.instance = fmt.Sprintf("%d-%s", os.Getpid(), session.Nouveau()[:8])
	nettoyerPartiels(cfg.Dossier) // restes d'une instance arrêtée sans pouvoir fermer
	nettoyerRestes()
	return s, nil
}

// CodeTelephone et CodePC renvoient les codes de la session (pour construire les URL).
func (s *Serveur) CodeTelephone() string { return s.codeTel }
func (s *Serveur) CodePC() string        { return s.codePC }

// DefinirURLTelephone fixe l'URL encodée dans le QR code.
func (s *Serveur) DefinirURLTelephone(u string) { s.urlTel = u }

// Fermer efface les envois inachevés.
func (s *Serveur) Fermer() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for d := range s.partiels {
		os.RemoveAll(d)
	}
	if s.temp != "" {
		os.RemoveAll(s.temp)
	}
}

// Dossier renvoie le dossier de réception actuel.
func (s *Serveur) Dossier() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.dossier
}

const recusAffiches = 100

// dossierPartiel : envois inachevés de cette instance, dans un sous-dossier qui lui est propre,
// pour que deux XendMe ouverts sur le même dossier ne s'effacent pas l'un l'autre.
func (s *Serveur) dossierPartiel(dossier string) string {
	return filepath.Join(dossier, ".xendme-partiel", s.instance)
}

// nettoyerPartiels efface les envois inachevés des instances qui ne tournent plus.
func nettoyerPartiels(dossier string) {
	racine := filepath.Join(dossier, ".xendme-partiel")
	entrees, _ := os.ReadDir(racine)
	for _, e := range entrees {
		pidTexte, _, _ := strings.Cut(e.Name(), "-")
		pid, err := strconv.Atoi(pidTexte)
		if e.IsDir() && err == nil && (pid == os.Getpid() || processusVivant(pid)) {
			continue
		}
		os.RemoveAll(filepath.Join(racine, e.Name()))
	}
}

// HandlerTelephone sert la page du téléphone sous /<code>/.
func (s *Serveur) HandlerTelephone() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", fichierWeb("telephone.html"))
	mux.HandleFunc("POST /api/envois", s.creerEnvoi)
	mux.HandleFunc("GET /api/envois/{id}", s.etatEnvoi)
	mux.HandleFunc("PUT /api/envois/{id}", s.morceau)
	mux.HandleFunc("GET /api/partages", s.partagesTelephone)
	mux.HandleFunc("GET /api/infos", s.infos)
	mux.HandleFunc("GET /partages/{id}/{nom}", s.telecharger)
	mux.Handle("GET /", statique())
	suivi := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.contact.Store(time.Now().UnixMilli())
		mux.ServeHTTP(w, r)
	})
	return securiser(s.codeTel, "", suivi)
}

// HandlerPC sert la page du PC sous /<code>/, seulement si on l'appelle par hote (127.0.0.1:port),
// ce qui bloque les sites web qui tenteraient de la joindre par un faux nom de domaine.
func (s *Serveur) HandlerPC(hote string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", fichierWeb("pc.html"))
	mux.HandleFunc("GET /qr.svg", s.qr)
	mux.HandleFunc("GET /api/etat", s.etat)
	mux.HandleFunc("POST /api/dossier", s.changerDossier)
	mux.HandleFunc("POST /api/ouvrir", s.ouvrirDossier)
	mux.HandleFunc("POST /api/reglages", s.changerReglages)
	mux.HandleFunc("POST /api/site", s.ouvrirSite)
	mux.HandleFunc("PUT /api/partages", s.ajouterPartage)
	mux.HandleFunc("DELETE /api/partages/{id}", s.retirerPartage)
	mux.Handle("GET /", statique())
	return securiser(s.codePC, hote, mux)
}

// securiser vérifie le code (en temps constant) et l'hôte, ajoute les en-têtes de sécurité,
// puis passe la suite du chemin à h. Toute erreur de code donne un simple 404.
func securiser(code, hote string, h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		en := w.Header()
		en.Set("X-Content-Type-Options", "nosniff")
		en.Set("Referrer-Policy", "no-referrer")
		en.Set("X-Frame-Options", "DENY")
		en.Set("Cache-Control", "no-store")
		en.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data: blob:; media-src 'self' blob:; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		if hote != "" && r.Host != hote {
			http.Error(w, "hôte refusé", http.StatusForbidden)
			return
		}
		reste := strings.TrimPrefix(r.URL.Path, "/")
		premier, suite, _ := strings.Cut(reste, "/")
		if !session.Egal(code, premier) {
			http.NotFound(w, r)
			return
		}
		if suite == "" && !strings.HasSuffix(r.URL.Path, "/") {
			http.Redirect(w, r, "/"+code+"/", http.StatusFound)
			return
		}
		r2 := r.Clone(r.Context())
		r2.URL.Path = "/" + suite
		r2.URL.RawPath = ""
		h.ServeHTTP(w, r2)
	})
}

func statique() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nom := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if nom == "telephone.html" || nom == "pc.html" {
			http.NotFound(w, r)
			return
		}
		servirWeb(w, r, nom)
	})
}

func fichierWeb(nom string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) { servirWeb(w, r, nom) }
}

func servirWeb(w http.ResponseWriter, r *http.Request, nom string) {
	b, err := fs.ReadFile(web.Fichiers, nom)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if path.Ext(nom) == ".woff2" {
		w.Header().Set("Content-Type", "font/woff2")
	} else if t := mime.TypeByExtension(path.Ext(nom)); t != "" {
		w.Header().Set("Content-Type", t)
	}
	w.Write(b)
}

func (s *Serveur) qr(w http.ResponseWriter, r *http.Request) {
	svg, err := QRSVG(s.urlTel)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "image/svg+xml")
	io.WriteString(w, svg)
}

// EnCours décrit un envoi pas encore terminé, pour la barre de progression du PC.
type EnCours struct {
	Nom    string `json:"nom"`
	Recu   int64  `json:"recu"`
	Taille int64  `json:"taille"`
}

func (s *Serveur) etat(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	// Les 100 derniers suffisent à la page du PC, même après des milliers de fichiers.
	recus := append([]Recu{}, s.recus[max(0, len(s.recus)-recusAffiches):]...)
	total := len(s.recus)
	enCours := []EnCours{}
	for _, e := range s.envois {
		if !e.fini && e.recuLu() > 0 {
			enCours = append(enCours, EnCours{Nom: e.nom, Recu: e.recuLu(), Taille: e.taille})
		}
	}
	dossier, miseAJour, verifier := s.dossier, s.miseAJour, s.verifier
	s.mu.Unlock()
	repondreJSON(w, http.StatusOK, map[string]any{"url": s.urlTel, "dossier": dossier, "recus": recus, "enCours": enCours,
		"version": s.cfg.Version, "miseAJour": miseAJour, "verifierMiseAJour": verifier,
		"partages": s.listePartages(), "libre": espaceLibre(dossier), "totalRecus": total,
		"telephone": time.Since(time.UnixMilli(s.contact.Load())) < 6*time.Second})
}

// infos donne au téléphone le nom du PC, pour afficher « Connecté à ... ». Rien d'autre.
func (s *Serveur) infos(w http.ResponseWriter, r *http.Request) {
	nom, err := os.Hostname()
	if err != nil || nom == "" {
		nom = "PC"
	}
	repondreJSON(w, http.StatusOK, map[string]string{"pc": nom})
}

func (s *Serveur) changerDossier(w http.ResponseWriter, r *http.Request) {
	var corps struct {
		Dossier string `json:"dossier"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 8<<10)).Decode(&corps); err != nil {
		repondreErreur(w, http.StatusBadRequest, "demande illisible")
		return
	}
	d := filepath.Clean(strings.TrimSpace(corps.Dossier))
	if !filepath.IsAbs(d) {
		repondreErreur(w, http.StatusBadRequest, "chemin complet attendu")
		return
	}
	if err := os.MkdirAll(d, 0o755); err != nil {
		repondreErreur(w, http.StatusBadRequest, "dossier impossible à créer")
		return
	}
	if s.cfg.AuChangementDeDossier != nil {
		if err := s.cfg.AuChangementDeDossier(d); err != nil {
			log.Println("réglages non enregistrés :", err)
		}
	}
	s.mu.Lock()
	s.dossier = d
	s.mu.Unlock()
	repondreJSON(w, http.StatusOK, map[string]string{"dossier": d})
}

// ouvrirDossier ouvre le dossier de réception dans l'explorateur. Jamais un fichier reçu.
func (s *Serveur) ouvrirDossier(w http.ResponseWriter, r *http.Request) {
	if err := ouvrirDansExplorateur(s.Dossier()); err != nil {
		repondreErreur(w, http.StatusInternalServerError, "ouverture impossible")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func repondreJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func repondreErreur(w http.ResponseWriter, code int, msg string) {
	repondreJSON(w, code, map[string]string{"erreur": msg})
}

// AnnoncerMiseAJour signale à la page du PC qu'une version plus récente existe.
func (s *Serveur) AnnoncerMiseAJour(version string) {
	s.mu.Lock()
	s.miseAJour = version
	s.mu.Unlock()
}

func (s *Serveur) changerReglages(w http.ResponseWriter, r *http.Request) {
	var corps struct {
		VerifierMiseAJour *bool `json:"verifierMiseAJour"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<10)).Decode(&corps); err != nil || corps.VerifierMiseAJour == nil {
		repondreErreur(w, http.StatusBadRequest, "réglage illisible")
		return
	}
	v := *corps.VerifierMiseAJour
	if s.cfg.AuChangementMiseAJour != nil {
		if err := s.cfg.AuChangementMiseAJour(v); err != nil {
			repondreErreur(w, http.StatusInternalServerError, "réglage non enregistré")
			return
		}
	}
	s.mu.Lock()
	s.verifier = v
	if !v {
		s.miseAJour = ""
	}
	s.mu.Unlock()
	w.WriteHeader(http.StatusNoContent)
}

// ouvrirSite ouvre la page de téléchargement du site dans le navigateur du système.
// L'adresse est fixe : la requête ne peut pas en choisir une autre.
func (s *Serveur) ouvrirSite(w http.ResponseWriter, r *http.Request) {
	if err := ouvrirLien(majour.PageTelechargement); err != nil {
		repondreErreur(w, http.StatusInternalServerError, "ouverture impossible")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
