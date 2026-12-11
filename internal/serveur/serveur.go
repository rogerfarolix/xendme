// Package serveur sert la page du téléphone (sur le réseau local, derrière le code du QR code)
// et la page du PC (sur 127.0.0.1 seulement, derrière un second code).
package serveur

import (
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"relais/internal/fichiers"
	"relais/internal/session"
	"relais/web"
)

// Config regroupe les réglages d'une session.
type Config struct {
	Dossier   string // où arrivent les fichiers
	TailleMax int64  // taille maximale d'un fichier, en octets
}

// Recu décrit un fichier arrivé sur le PC.
type Recu struct {
	Nom    string    `json:"nom"`
	Taille int64     `json:"taille"`
	Quand  time.Time `json:"quand"`
}

// Serveur porte l'état d'une session Relais. Tout est en mémoire : fermer Relais efface tout.
type Serveur struct {
	cfg     Config
	codeTel string
	codePC  string
	urlTel  string

	mu    sync.Mutex
	recus []Recu
}

// Nouveau prépare une session avec deux codes neufs.
func Nouveau(cfg Config) (*Serveur, error) {
	if cfg.TailleMax <= 0 {
		cfg.TailleMax = 64 << 30
	}
	if err := os.MkdirAll(cfg.Dossier, 0o755); err != nil {
		return nil, err
	}
	s := &Serveur{cfg: cfg, codeTel: session.Nouveau(), codePC: session.Nouveau()}
	os.RemoveAll(s.dossierPartiel())
	if err := os.MkdirAll(s.dossierPartiel(), 0o755); err != nil {
		return nil, err
	}
	cacher(s.dossierPartiel())
	return s, nil
}

// CodeTelephone et CodePC renvoient les codes de la session (pour construire les URL).
func (s *Serveur) CodeTelephone() string { return s.codeTel }
func (s *Serveur) CodePC() string        { return s.codePC }

// DefinirURLTelephone fixe l'URL encodée dans le QR code.
func (s *Serveur) DefinirURLTelephone(u string) { s.urlTel = u }

// Fermer efface les envois inachevés.
func (s *Serveur) Fermer() { os.RemoveAll(s.dossierPartiel()) }

func (s *Serveur) dossierPartiel() string { return filepath.Join(s.cfg.Dossier, ".relais-partiel") }

// HandlerTelephone sert la page du téléphone sous /<code>/.
func (s *Serveur) HandlerTelephone() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", fichierWeb("telephone.html"))
	mux.HandleFunc("PUT /envoi", s.recevoir)
	mux.Handle("GET /", statique())
	return securiser(s.codeTel, "", mux)
}

// HandlerPC sert la page du PC sous /<code>/, seulement si on l'appelle par hote (127.0.0.1:port),
// ce qui bloque les sites web qui tenteraient de la joindre par un faux nom de domaine.
func (s *Serveur) HandlerPC(hote string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", fichierWeb("pc.html"))
	mux.HandleFunc("GET /qr.svg", s.qr)
	mux.HandleFunc("GET /api/etat", s.etat)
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
	if t := mime.TypeByExtension(path.Ext(nom)); t != "" {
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

func (s *Serveur) etat(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	recus := append([]Recu{}, s.recus...)
	s.mu.Unlock()
	repondreJSON(w, http.StatusOK, map[string]any{"url": s.urlTel, "dossier": s.cfg.Dossier, "recus": recus})
}

// recevoir accepte un fichier entier envoyé en PUT (en-tête X-Nom), écrit en flux.
func (s *Serveur) recevoir(w http.ResponseWriter, r *http.Request) {
	nomBrut, err := urlDecode(r.Header.Get("X-Nom"))
	if err != nil {
		repondreErreur(w, http.StatusBadRequest, "nom illisible")
		return
	}
	nom, err := fichiers.NomSur(nomBrut)
	if err != nil {
		repondreErreur(w, http.StatusUnsupportedMediaType, err.Error())
		return
	}
	n := r.ContentLength
	if n <= 0 || n > s.cfg.TailleMax {
		repondreErreur(w, http.StatusRequestEntityTooLarge, "taille refusée")
		return
	}
	tmp, err := os.CreateTemp(s.dossierPartiel(), "envoi-*.part")
	if err != nil {
		repondreErreur(w, http.StatusInternalServerError, "écriture impossible")
		return
	}
	ecrit, err := io.Copy(tmp, http.MaxBytesReader(w, r.Body, n))
	tmp.Close()
	if err != nil || ecrit != n {
		os.Remove(tmp.Name())
		repondreErreur(w, http.StatusBadRequest, "envoi incomplet")
		return
	}
	dest, err := fichiers.DeplacerUnique(tmp.Name(), s.cfg.Dossier, nom)
	if err != nil {
		os.Remove(tmp.Name())
		repondreErreur(w, http.StatusInternalServerError, "écriture impossible")
		return
	}
	final := filepath.Base(dest)
	s.mu.Lock()
	s.recus = append(s.recus, Recu{Nom: final, Taille: n, Quand: time.Now()})
	s.mu.Unlock()
	log.Printf("reçu : %s (%d Mo)", final, n>>20)
	repondreJSON(w, http.StatusOK, map[string]any{"nom": final})
}

func repondreJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func repondreErreur(w http.ResponseWriter, code int, msg string) {
	repondreJSON(w, code, map[string]string{"erreur": msg})
}

func urlDecode(s string) (string, error) {
	if s == "" {
		return "", errors.New("vide")
	}
	return url.PathUnescape(s)
}
