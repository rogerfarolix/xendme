// Package majour demande au site de XendMe s'il existe une version plus récente.
// Une seule requête GET vers une adresse fixe, sans rien envoyer d'autre que « XendMe/<version> » :
// pas d'identifiant, pas de statistique. Rien n'est jamais téléchargé ni installé automatiquement.
package majour

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
)

// Adresse est le fichier de version publié par le site (mis à jour toutes les heures depuis GitHub).
// Variable et non constante pour qu'un test de bout en bout puisse la remplacer à la compilation
// (-ldflags "-X github.com/rogerfarolix/xendme/internal/majour.Adresse=..."), jamais à l'exécution.
var Adresse = "https://xendme.nealix.org/version.json"

// PageTelechargement est la page ouverte quand l'utilisateur clique sur « Télécharger ».
const PageTelechargement = "https://xendme.nealix.org/#telecharger"

const tailleMax = 4 << 10

var motif = regexp.MustCompile(`^(0|[1-9][0-9]{0,3})\.(0|[1-9][0-9]{0,3})\.(0|[1-9][0-9]{0,3})$`)

// EstPublication dit si v est une version publiée (« 1.2.0 ») et non une compilation locale (« dev », « 1.2.0-test »).
func EstPublication(v string) bool { return motif.MatchString(v) }

func morceaux(v string) ([3]int, error) {
	m := motif.FindStringSubmatch(v)
	if m == nil {
		return [3]int{}, fmt.Errorf("version illisible : %q", v)
	}
	var n [3]int
	for i := range n {
		n[i], _ = strconv.Atoi(m[i+1])
	}
	return n, nil
}

// Comparer renvoie -1, 0 ou 1 selon que a est plus ancienne, égale ou plus récente que b.
func Comparer(a, b string) (int, error) {
	na, err := morceaux(a)
	if err != nil {
		return 0, err
	}
	nb, err := morceaux(b)
	if err != nil {
		return 0, err
	}
	for i := range na {
		if na[i] != nb[i] {
			if na[i] < nb[i] {
				return -1, nil
			}
			return 1, nil
		}
	}
	return 0, nil
}

// Verifier lit le fichier de version à l'adresse donnée et renvoie la version disponible si elle est plus
// récente que actuelle, "" sinon. Toute réponse inattendue est une erreur (et ne montre rien à l'utilisateur).
func Verifier(ctx context.Context, client *http.Client, adresse, actuelle string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, adresse, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "XendMe/"+actuelle)
	rep, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer rep.Body.Close()
	if rep.StatusCode != http.StatusOK {
		return "", fmt.Errorf("réponse %d", rep.StatusCode)
	}
	corps, err := io.ReadAll(io.LimitReader(rep.Body, tailleMax+1))
	if err != nil {
		return "", err
	}
	if len(corps) > tailleMax {
		return "", errors.New("réponse trop longue")
	}
	var d struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(corps, &d); err != nil {
		return "", err
	}
	d.Version = strings.TrimSpace(d.Version)
	c, err := Comparer(d.Version, actuelle)
	if err != nil {
		return "", err
	}
	if c > 0 {
		return d.Version, nil
	}
	return "", nil
}
