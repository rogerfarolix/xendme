package majour

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestComparer(t *testing.T) {
	cas := []struct {
		a, b string
		r    int
	}{
		{"1.2.0", "1.3.0", -1}, {"1.3.0", "1.2.0", 1}, {"1.2.0", "1.2.0", 0},
		{"1.10.0", "1.9.9", 1}, {"2.0.0", "1.99.99", 1}, {"1.2.10", "1.2.9", 1},
	}
	for _, c := range cas {
		if got, err := Comparer(c.a, c.b); err != nil || got != c.r {
			t.Errorf("Comparer(%s, %s) = %d, %v ; attendu %d", c.a, c.b, got, err, c.r)
		}
	}
	for _, faux := range []string{"dev", "1.2", "1.2.0-test", "v1.2.0", "1.2.x", "", "01.2.3x"} {
		if _, err := Comparer(faux, "1.2.0"); err == nil {
			t.Errorf("Comparer(%q) devrait échouer", faux)
		}
	}
}

func TestEstPublication(t *testing.T) {
	for v, attendu := range map[string]bool{"1.2.0": true, "10.0.3": true, "dev": false, "1.2.0-test": false, "": false} {
		if EstPublication(v) != attendu {
			t.Errorf("EstPublication(%q) != %v", v, attendu)
		}
	}
}

func serveurDeVersion(t *testing.T, statut int, corps string) *httptest.Server {
	t.Helper()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || !strings.HasPrefix(r.UserAgent(), "XendMe/") || r.URL.RawQuery != "" {
			t.Errorf("requête inattendue : %s %s %q", r.Method, r.URL, r.UserAgent())
		}
		w.WriteHeader(statut)
		w.Write([]byte(corps))
	}))
	t.Cleanup(ts.Close)
	return ts
}

func TestVerifier(t *testing.T) {
	cas := []struct {
		nom, corps, attendu string
		statut              int
		erreur              bool
	}{
		{"plus récente", `{"version":"1.3.0"}`, "1.3.0", 200, false},
		{"la même", `{"version":"1.2.0"}`, "", 200, false},
		{"plus ancienne", `{"version":"1.1.0"}`, "", 200, false},
		{"version farfelue", `{"version":"<script>"}`, "", 200, true},
		{"pas du JSON", `bonjour`, "", 200, true},
		{"erreur serveur", `{"version":"9.9.9"}`, "", 500, true},
		{"réponse énorme", `{"version":"1.3.0","x":"` + strings.Repeat("a", 100000) + `"}`, "", 200, true},
	}
	for _, c := range cas {
		ts := serveurDeVersion(t, c.statut, c.corps)
		got, err := Verifier(context.Background(), ts.Client(), ts.URL+"/version.json", "1.2.0")
		if got != c.attendu || (err != nil) != c.erreur {
			t.Errorf("%s : %q, %v", c.nom, got, err)
		}
	}
}

func TestVerifierAbandonneSiLeServeurTraine(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(3 * time.Second):
		case <-r.Context().Done():
		}
	}))
	defer ts.Close()
	ctx, annuler := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer annuler()
	debut := time.Now()
	if _, err := Verifier(ctx, ts.Client(), ts.URL, "1.2.0"); err == nil || time.Since(debut) > time.Second {
		t.Fatalf("doit abandonner vite : %v après %v", err, time.Since(debut))
	}
}
