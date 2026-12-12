package serveur

import (
	"fmt"
	"io"
	"log"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/rogerfarolix/xendme/internal/fichiers"
	"github.com/rogerfarolix/xendme/internal/session"
)

// Du PC vers le téléphone :
//
//	PC        PUT    /api/partages?nom=X   corps = le fichier -> {id, nom, taille}
//	PC        DELETE /api/partages/{id}
//	téléphone GET    /api/partages         -> [{id, nom, taille}]
//	téléphone GET    /partages/{id}/{nom}  -> le fichier, avec reprise (en-tête Range)
//
// Les fichiers déposés sont copiés dans un dossier temporaire effacé quand on ferme XendMe.

// Partage est un fichier mis à disposition du téléphone.
type Partage struct {
	ID     string    `json:"id"`
	Nom    string    `json:"nom"`
	Taille int64     `json:"taille"`
	Quand  time.Time `json:"-"`
	chemin string
}

func (s *Serveur) dossierPartages() (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.temp == "" {
		// Le numéro du processus dans le nom permet de nettoyer au démarrage les restes d'un XendMe tué.
		d, err := os.MkdirTemp("", fmt.Sprintf("%s%d-", prefixeTemp, os.Getpid()))
		if err != nil {
			return "", err
		}
		s.temp = d
	}
	return s.temp, nil
}

const prefixeTemp = "xendme-partage-"

// nettoyerRestes efface les dossiers temporaires laissés par un XendMe qui n'a pas pu se fermer proprement
// (tué, plantage, coupure de courant). Ceux d'un XendMe encore ouvert sont gardés.
func nettoyerRestes() {
	dossiers, _ := filepath.Glob(filepath.Join(os.TempDir(), prefixeTemp+"*"))
	for _, d := range dossiers {
		reste := strings.TrimPrefix(filepath.Base(d), prefixeTemp)
		pidTexte, _, _ := strings.Cut(reste, "-")
		pid, err := strconv.Atoi(pidTexte)
		if err == nil && (pid == os.Getpid() || processusVivant(pid)) {
			continue
		}
		os.RemoveAll(d)
	}
}

func (s *Serveur) ajouterPartage(w http.ResponseWriter, r *http.Request) {
	nom, err := fichiers.NomSur(r.URL.Query().Get("nom"))
	if err != nil {
		repondreErreur(w, http.StatusBadRequest, err.Error())
		return
	}
	n := r.ContentLength
	if n <= 0 || n > s.cfg.TailleMax {
		repondreErreur(w, http.StatusRequestEntityTooLarge, "taille refusée")
		return
	}
	dossier, err := s.dossierPartages()
	if err != nil {
		repondreErreur(w, http.StatusInternalServerError, "écriture impossible")
		return
	}
	if libre := espaceLibre(dossier); libre >= 0 && libre < n+margeDisque {
		repondreErreur(w, http.StatusInsufficientStorage, "disque plein")
		return
	}
	p := &Partage{ID: session.Nouveau(), Nom: nom, Taille: n, Quand: time.Now()}
	if err := os.Mkdir(filepath.Join(dossier, p.ID), 0o755); err != nil {
		repondreErreur(w, http.StatusInternalServerError, "écriture impossible")
		return
	}
	p.chemin = filepath.Join(dossier, p.ID, nom)
	f, err := os.OpenFile(p.chemin, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		repondreErreur(w, http.StatusInternalServerError, "écriture impossible")
		return
	}
	ecrit, err := io.CopyBuffer(f, http.MaxBytesReader(w, r.Body, n), make([]byte, 1<<20))
	if errClose := f.Close(); err == nil {
		err = errClose
	}
	if err != nil || ecrit != n {
		os.RemoveAll(filepath.Dir(p.chemin))
		if err != nil && disquePlein(err) {
			repondreErreur(w, http.StatusInsufficientStorage, "disque plein")
			return
		}
		repondreErreur(w, http.StatusBadRequest, "ajout incomplet")
		return
	}
	s.mu.Lock()
	s.partages[p.ID] = p
	s.mu.Unlock()
	log.Printf("à envoyer au téléphone : %s (%d Mo)", nom, n>>20)
	repondreJSON(w, http.StatusCreated, p)
}

func (s *Serveur) retirerPartage(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	p, ok := s.partages[r.PathValue("id")]
	delete(s.partages, r.PathValue("id"))
	s.mu.Unlock()
	if !ok {
		repondreErreur(w, http.StatusNotFound, "fichier inconnu")
		return
	}
	// Sous Windows, un téléchargement en cours peut garder le fichier ouvert : on réessaie plus tard en fermant.
	os.RemoveAll(filepath.Dir(p.chemin))
	w.WriteHeader(http.StatusNoContent)
}

func (s *Serveur) listePartages() []*Partage {
	s.mu.Lock()
	defer s.mu.Unlock()
	l := make([]*Partage, 0, len(s.partages))
	for _, p := range s.partages {
		l = append(l, p)
	}
	sort.Slice(l, func(i, j int) bool { return l[i].Quand.After(l[j].Quand) })
	return l
}

func (s *Serveur) partagesTelephone(w http.ResponseWriter, r *http.Request) {
	repondreJSON(w, http.StatusOK, s.listePartages())
}

func (s *Serveur) telecharger(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	p := s.partages[r.PathValue("id")]
	s.mu.Unlock()
	if p == nil {
		http.NotFound(w, r)
		return
	}
	f, err := os.Open(p.chemin)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename*=UTF-8''%s", url.PathEscape(p.Nom)))
	// Le fichier est téléchargé, jamais affiché : seuls les vrais types photo et vidéo gardent leur type
	// (pour « Enregistrer la vidéo » sur iPhone), tout le reste passe en octets bruts, et la page est
	// isolée (sandbox) au cas où un navigateur l'afficherait quand même.
	w.Header().Set("Content-Type", typePartage(p.Nom))
	w.Header().Set("Content-Security-Policy", "sandbox; default-src 'none'")
	w.Header().Set("ETag", `"`+p.ID+`"`)
	// ServeContent gère Range et If-Range : un téléchargement coupé reprend où il s'était arrêté.
	http.ServeContent(w, r, p.Nom, fi.ModTime(), f)
}

// typePartage renvoie le type MIME d'un fichier partagé : image/* ou video/* pour les photos et vidéos,
// application/octet-stream pour tout le reste (HTML, SVG, scripts, programmes...).
func typePartage(nom string) string {
	t := mime.TypeByExtension(strings.ToLower(filepath.Ext(nom)))
	if t, _, _ = strings.Cut(t, ";"); (strings.HasPrefix(t, "video/") || strings.HasPrefix(t, "image/")) && t != "image/svg+xml" {
		return t
	}
	return "application/octet-stream"
}
