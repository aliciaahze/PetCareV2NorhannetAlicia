package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"petcarev2/models"
	"petcarev2/services"
)

type apiTestChiens struct {
	races []models.Race
	groupes []models.Groupe
	erreur error
}

func (a apiTestChiens) Races(context.Context) ([]models.Race, error) {
	return append([]models.Race(nil), a.races...), a.erreur
}

func (a apiTestChiens) Groupes(context.Context) ([]models.Groupe, error) {
	return append([]models.Groupe(nil), a.groupes...), a.erreur
}

func (a apiTestChiens) Race(_ context.Context, id string) (models.Race, error) {
	for _, race := range a.races {
		if race.ID == id { return race, a.erreur }
	}
	return models.Race{}, services.ErrRaceIntrouvable
}

func donneesTestChiens(t *testing.T) apiTestChiens {
	t.Helper()
	var api apiTestChiens
	err := json.Unmarshal([]byte(`[
		{"id":"a","attributes":{"name":"Affenpinscher","origin":{"country":"Germany"},"other_names":["Monkey Terrier"],"traits":{"energy":3,"apartment_friendly":5},"life":{"min":14,"max":16}},"relationships":{"group":{"data":{"id":"g1"}}}},
		{"id":"b","attributes":{"name":"Beagle","traits":{"energy":4,"apartment_friendly":2}},"relationships":{"group":{"data":{"id":"g2"}}}}
	]`), &api.races)
	if err != nil { t.Fatal(err) }
	err = json.Unmarshal([]byte(`[{"id":"g1","attributes":{"name":"Toy Group"}},{"id":"g2","attributes":{"name":"Hound Group"}}]`), &api.groupes)
	if err != nil { t.Fatal(err) }
	return api
}

func TestCatalogueEtFiche(t *testing.T) {
	pages, err := NouvellesPages("../templates")
	if err != nil { t.Fatal(err) }
	pages.api = donneesTestChiens(t)
	tests := []struct {
		chemin string
		handler http.HandlerFunc
		code int
		texte string
	}{
		{"/chiens?q=monkey&groupe=g1&energie=3&appartement=5",pages.Chiens,200,"Affenpinscher"},
		{"/chiens?q=inconnue",pages.Chiens,200,"Aucune race"},
		{"/chien?id=a",pages.DetailChien,200,"14–16 ans"},
		{"/chien?id=inconnue",pages.DetailChien,404,"Erreur 404"},
		{"/chien",pages.DetailChien,400,"Erreur 400"},
	}
	for _, test := range tests {
		rec := httptest.NewRecorder()
		test.handler(rec, httptest.NewRequest(http.MethodGet,test.chemin,nil))
		if rec.Code != test.code || !strings.Contains(rec.Body.String(),test.texte) {
			t.Errorf("%s : HTTP %d, texte attendu %q",test.chemin,rec.Code,test.texte)
		}
	}
	pages.api = apiTestChiens{erreur:errors.New("panne")}
	rec := httptest.NewRecorder()
	pages.Chiens(rec, httptest.NewRequest(http.MethodGet,"/chiens",nil))
	if rec.Code != http.StatusServiceUnavailable { t.Errorf("panne : HTTP %d", rec.Code) }
}

func TestFiltresEtPagination(t *testing.T) {
	api := donneesTestChiens(t)
	c := lireCriteresChiens(url.Values{"q":{"Germany"},"groupe":{"g1"},"energie":{"3"},"appartement":{"5"},"par_page":{"10"}})
	resultats := filtrerChiens(api.races,c)
	if len(resultats)!=1 || resultats[0].ID!="a" { t.Fatal("filtres cumulés incorrects") }
	c.Energie=4
	if len(filtrerChiens(api.races,c))!=0 { t.Fatal("le filtre énergie n'a pas été appliqué") }
	var races []models.Race
	for i:=0;i<23;i++ { races=append(races,api.races[0]) }
	c.Page=2
	page,pagination:=paginerChiens(races,c)
	if len(page)!=10 || pagination.Pages!=3 || !strings.Contains(pagination.Suivant,"groupe=g1") { t.Fatal("pagination incorrecte") }
	c.Page=999
	page,pagination=paginerChiens(races,c)
	if len(page)!=3 || pagination.Page!=3 { t.Fatal("page hors limites non gérée") }
	page,pagination=paginerChiens(nil,c)
	if len(page)!=0 || pagination.Page!=1 { t.Fatal("collection vide non gérée") }
}
