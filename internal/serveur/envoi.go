package serveur

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash"
	"hash/crc32"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/rogerfarolix/xendme/internal/fichiers"
	"github.com/rogerfarolix/xendme/internal/session"
)

// Envoi par morceaux, du téléphone vers le PC :
//
//	POST /api/envois        {nom, taille, modifie} -> {id, recu}   (reprend un envoi inachevé du même fichier)
//	GET  /api/envois/{id}   -> {recu, taille, fini, nom}
//	PUT  /api/envois/{id}?debut=N&crc=X   corps = octets N à N+len ; refusé (409) si N n'est pas ce qui est
//	                                     déjà reçu, (422) si le CRC-32 du morceau ne correspond pas.
//
// Chaque morceau est écrit en flux à la suite du fichier partiel. S'il arrive coupé ou abîmé, il est retiré
// du fichier : le téléphone redemande où on en est et renvoie ce morceau depuis son début.

const (
	morceauMax     = 64 << 20 // taille maximale d'un morceau accepté
	envoisOuverts  = 200      // envois inachevés simultanés au plus, pour borner la mémoire
	envoisMax      = 20000    // envois au total dans une session (terminés compris)
	longueurNomMax = 1024
	margeDisque    = 256 << 20        // on garde toujours au moins 256 Mo libres sur le disque du PC
	dureeAbandon   = 30 * time.Minute // un envoi sans aucune activité pendant ce temps est effacé
	dureeSouvenir  = 10 * time.Minute // un envoi terminé reste consultable (reprise d'une réponse perdue)
)

// elaguer oublie les envois terminés depuis longtemps et efface les envois abandonnés.
// Appelé avec s.mu verrouillé.
func (s *Serveur) elaguer() {
	maintenant := time.Now().UnixMilli()
	for id, e := range s.envois {
		inactif := time.Duration(maintenant-e.activite.Load()) * time.Millisecond
		switch {
		case e.fini && inactif > dureeSouvenir:
			delete(s.envois, id)
		case !e.fini && inactif > dureeAbandon && e.ecriture.TryLock():
			delete(s.envois, id)
			delete(s.parCle, e.cle)
			os.Remove(e.partiel)
			e.ecriture.Unlock()
		}
	}
}

type envoi struct {
	id, cle, nom, dossier, partiel string
	taille                         int64
	modifie                        time.Time
	recu                           atomic.Int64
	valide                         atomic.Int64 // position validée : fin du dernier morceau traité (annoncée au téléphone)
	ecriture                       sync.Mutex   // un seul morceau à la fois
	fini                           bool         // protégé par Serveur.mu
	nomFinal                       string       // protégé par Serveur.mu
	verifie                        string       // protégé par Serveur.mu
	activite                       atomic.Int64 // dernière écriture ou création (Unix ms)
}

func (e *envoi) recuLu() int64 { return e.recu.Load() }

// valideLu est la seule position annoncée au téléphone : jamais au milieu d'un morceau en cours d'écriture.
func (e *envoi) valideLu() int64 { return e.valide.Load() }

type demandeEnvoi struct {
	Nom     string `json:"nom"`
	Taille  int64  `json:"taille"`
	Modifie int64  `json:"modifie"` // millisecondes depuis 1970 (File.lastModified)
}

func (s *Serveur) creerEnvoi(w http.ResponseWriter, r *http.Request) {
	var d demandeEnvoi
	if err := json.NewDecoder(io.LimitReader(r.Body, 8<<10)).Decode(&d); err != nil || len(d.Nom) > longueurNomMax {
		repondreErreur(w, http.StatusBadRequest, "demande illisible")
		return
	}
	nom, err := fichiers.NomSur(d.Nom)
	if err != nil {
		repondreErreur(w, http.StatusBadRequest, err.Error())
		return
	}
	if d.Taille <= 0 || d.Taille > s.cfg.TailleMax {
		repondreErreur(w, http.StatusRequestEntityTooLarge, "taille refusée")
		return
	}
	cle := fmt.Sprintf("%s|%d|%d", d.Nom, d.Taille, d.Modifie)

	s.mu.Lock()
	defer s.mu.Unlock()
	s.elaguer()
	if e, ok := s.parCle[cle]; ok && !e.fini {
		e.activite.Store(time.Now().UnixMilli())
		repondreJSON(w, http.StatusOK, map[string]any{"id": e.id, "recu": e.valideLu()})
		return
	}
	// Place nécessaire : ce fichier plus ce qui reste à recevoir pour les envois déjà ouverts.
	reserve := d.Taille + margeDisque
	for _, e := range s.parCle {
		reserve += e.taille - e.recuLu()
	}
	if libre := espaceLibre(s.dossier); libre >= 0 && libre < reserve {
		repondreErreur(w, http.StatusInsufficientStorage, "disque plein")
		return
	}
	if len(s.parCle) >= envoisOuverts || len(s.envois) >= envoisMax {
		repondreErreur(w, http.StatusTooManyRequests, "trop d'envois en cours")
		return
	}
	dp := s.dossierPartiel(s.dossier)
	if err := os.MkdirAll(dp, 0o755); err != nil {
		repondreErreur(w, http.StatusInternalServerError, "écriture impossible")
		return
	}
	cacher(filepath.Dir(dp))
	s.partiels[dp] = true
	e := &envoi{id: session.Nouveau(), cle: cle, nom: nom, dossier: s.dossier, taille: d.Taille}
	e.partiel = filepath.Join(dp, e.id+".part")
	if d.Modifie > 0 {
		e.modifie = time.UnixMilli(d.Modifie)
	}
	f, err := os.OpenFile(e.partiel, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		repondreErreur(w, http.StatusInternalServerError, "écriture impossible")
		return
	}
	f.Close()
	e.activite.Store(time.Now().UnixMilli())
	s.envois[e.id] = e
	s.parCle[cle] = e
	repondreJSON(w, http.StatusCreated, map[string]any{"id": e.id, "recu": 0})
}

func (s *Serveur) trouverEnvoi(id string) *envoi {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.envois[id]
}

func (s *Serveur) etatEnvoi(w http.ResponseWriter, r *http.Request) {
	e := s.trouverEnvoi(r.PathValue("id"))
	if e == nil {
		repondreErreur(w, http.StatusNotFound, "envoi inconnu")
		return
	}
	s.mu.Lock()
	rep := map[string]any{"recu": e.valideLu(), "taille": e.taille, "fini": e.fini, "nom": e.nomFinal, "verifie": e.verifie}
	s.mu.Unlock()
	repondreJSON(w, http.StatusOK, rep)
}

func (s *Serveur) morceau(w http.ResponseWriter, r *http.Request) {
	e := s.trouverEnvoi(r.PathValue("id"))
	if e == nil {
		repondreErreur(w, http.StatusNotFound, "envoi inconnu")
		return
	}
	if !e.ecriture.TryLock() {
		repondreJSON(w, http.StatusConflict, map[string]any{"erreur": "morceau déjà en cours", "recu": e.valideLu()})
		return
	}
	defer e.ecriture.Unlock()
	defer func() { e.valide.Store(e.recuLu()) }() // s'exécute avant Unlock

	debut, err := strconv.ParseInt(r.URL.Query().Get("debut"), 10, 64)
	crcAttendu, errCRC := strconv.ParseUint(r.URL.Query().Get("crc"), 16, 32)
	n := r.ContentLength
	recu := e.recuLu()
	// Empreinte SHA-256 du fichier entier, jointe par le téléphone au dernier morceau seulement.
	var empreinte []byte
	if texte := r.URL.Query().Get("empreinte"); texte != "" {
		empreinte, err = hex.DecodeString(texte)
		if err != nil || len(empreinte) != sha256.Size || debut+n != e.taille {
			repondreErreur(w, http.StatusBadRequest, "empreinte refusée")
			return
		}
	}
	switch {
	case err != nil || errCRC != nil || debut < 0 || n <= 0 || n > morceauMax || debut+n > e.taille:
		repondreErreur(w, http.StatusBadRequest, "morceau refusé")
		return
	case debut != recu:
		repondreJSON(w, http.StatusConflict, map[string]any{"erreur": "position inattendue", "recu": recu})
		return
	}

	e.activite.Store(time.Now().UnixMilli())
	defer func() { e.activite.Store(time.Now().UnixMilli()) }()
	// La place a été réservée à la création, mais le disque a pu se remplir depuis (autre programme).
	if libre := espaceLibre(e.dossier); libre >= 0 && libre < n+margeDisque {
		repondreErreur(w, http.StatusInsufficientStorage, "disque plein")
		return
	}
	f, err := os.OpenFile(e.partiel, os.O_WRONLY, 0)
	if err != nil {
		repondreErreur(w, http.StatusGone, "envoi expiré")
		return
	}
	h := crc32.NewIEEE()
	if _, err = f.Seek(recu, io.SeekStart); err == nil {
		// compteur : la progression avance pendant l'écriture, pour la barre du PC.
		_, err = io.CopyBuffer(&compteur{f: f, e: e, h: h}, http.MaxBytesReader(w, r.Body, n), make([]byte, 1<<20))
	}
	abime := err == nil && h.Sum32() != uint32(crcAttendu)
	if err != nil || abime {
		// Morceau coupé ou abîmé : on le retire, le fichier reste exactement les octets vérifiés.
		f.Truncate(debut)
		e.recu.Store(debut)
	}
	if errClose := f.Close(); err == nil {
		err = errClose
	}
	switch {
	case abime:
		repondreErreur(w, http.StatusUnprocessableEntity, "morceau abîmé en route")
		return
	case err != nil && disquePlein(err):
		repondreErreur(w, http.StatusInsufficientStorage, "disque plein")
		return
	case err != nil:
		repondreJSON(w, http.StatusBadRequest, map[string]any{"erreur": "morceau incomplet", "recu": e.recuLu()})
		return
	}
	if e.recuLu() < e.taille {
		repondreJSON(w, http.StatusOK, map[string]any{"recu": e.recuLu()})
		return
	}
	nomFinal, verifie, err := s.terminer(e, empreinte)
	if err != nil {
		log.Println("fin d'envoi :", err)
		repondreErreur(w, http.StatusInternalServerError, "écriture impossible")
		return
	}
	repondreJSON(w, http.StatusOK, map[string]any{"recu": e.taille, "fini": true, "nom": nomFinal, "verifie": verifie})
}

// terminer place le fichier complet dans le dossier, sous un nom libre, avec sa date d'origine.
// Si le téléphone a donné l'empreinte, le fichier écrit est relu et comparé : "identique" ou "different".
func (s *Serveur) terminer(e *envoi, empreinte []byte) (string, string, error) {
	dest, err := fichiers.DeplacerUnique(e.partiel, e.dossier, e.nom)
	if err != nil {
		// L'envoi ne pourra pas aboutir : on le libère pour qu'il ne bloque pas les suivants.
		s.mu.Lock()
		delete(s.parCle, e.cle)
		delete(s.envois, e.id)
		s.mu.Unlock()
		os.Remove(e.partiel)
		return "", "", err
	}
	verifie := ""
	if empreinte != nil {
		verifie = "different"
		if calculee, err := empreinteFichier(dest); err == nil && subtle.ConstantTimeCompare(calculee, empreinte) == 1 {
			verifie = "identique"
		}
	}
	// Marque « venu d'ailleurs » : Windows avertira avant d'ouvrir un programme reçu.
	// Avant Chtimes : écrire la marque change la date de modification du fichier.
	if err := fichiers.MarquerVenuDAilleurs(dest); err != nil {
		log.Printf("marque Zone.Identifier impossible sur %s : %v", dest, err)
	}
	if !e.modifie.IsZero() {
		os.Chtimes(dest, time.Now(), e.modifie)
	}
	nomFinal := filepath.Base(dest)
	s.mu.Lock()
	e.fini, e.nomFinal, e.verifie = true, nomFinal, verifie
	delete(s.parCle, e.cle)
	s.recus = append(s.recus, Recu{Nom: nomFinal, Taille: e.taille, Quand: time.Now(), Verifie: verifie, Programme: fichiers.EstProgramme(nomFinal)})
	s.mu.Unlock()
	log.Printf("reçu : %s (%d Mo) %s", nomFinal, e.taille>>20, verifie)
	return nomFinal, verifie, nil
}

// empreinteFichier calcule le SHA-256 d'un fichier en le lisant en flux.
func empreinteFichier(chemin string) ([]byte, error) {
	f, err := os.Open(chemin)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.CopyBuffer(h, f, make([]byte, 1<<20)); err != nil {
		return nil, err
	}
	return h.Sum(nil), nil
}

type compteur struct {
	f *os.File
	e *envoi
	h hash.Hash32
}

func (c *compteur) Write(p []byte) (int, error) {
	n, err := c.f.Write(p)
	c.h.Write(p[:n])
	c.e.recu.Add(int64(n))
	return n, err
}
