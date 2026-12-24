package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAccueil(t *testing.T) {
	pages, err := NouvellesPages("../templates")
	if err != nil {
		t.Fatal(err)
	}

	cas := []struct {
		methode string
		chemin  string
		code    int
		texte   string
	}{
		{http.MethodGet, "/", http.StatusOK, "Comprendre son chien"},
		{http.MethodGet, "/inconnue", http.StatusNotFound, "Cette page n&#39;existe pas."},
		{http.MethodPost, "/", http.StatusMethodNotAllowed, "Cette action n&#39;est pas autorisée."},
	}

	for _, c := range cas {
		t.Run(c.methode+" "+c.chemin, func(t *testing.T) {
			reponse := httptest.NewRecorder()
			pages.Accueil(reponse, httptest.NewRequest(c.methode, c.chemin, nil))

			if reponse.Code != c.code {
				t.Errorf("code reçu %d, attendu %d", reponse.Code, c.code)
			}
			if !strings.Contains(reponse.Body.String(), c.texte) {
				t.Errorf("texte attendu absent : %s", c.texte)
			}
			if !strings.Contains(reponse.Body.String(), "<footer>") {
				t.Error("footer commun absent")
			}
		})
	}
}
