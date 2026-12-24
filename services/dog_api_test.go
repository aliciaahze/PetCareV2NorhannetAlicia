package services

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDogAPI(t *testing.T) {
	serveur := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/breeds":
			if r.URL.Query().Get("page[number]") == "1" {
				w.Write([]byte(`{"data":[{"id":"race-1","attributes":{"name":"Affenpinscher","traits":{"energy":3}}}],"meta":{"pagination":{"next":2}}}`))
			} else {
				w.Write([]byte(`{"data":[{"id":"race-2","attributes":{"name":"Beagle"}}],"meta":{"pagination":{"next":null}}}`))
			}
		case "/breeds/race-1":
			w.Write([]byte(`{"data":{"id":"race-1","attributes":{"name":"Affenpinscher","life":{"min":14,"max":16}}}}`))
		case "/groups":
			w.Write([]byte(`{"data":[{"id":"groupe-1","attributes":{"name":"Toy Group"}}]}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer serveur.Close()

	api := NouvelleDogAPI(serveur.URL)
	ctx := context.Background()

	races, err := api.Races(ctx)
	if err != nil || len(races) != 2 || races[0].Attributs.Nom != "Affenpinscher" {
		t.Fatalf("collection incorrecte : %v, %v", races, err)
	}

	race, err := api.Race(ctx, "race-1")
	if err != nil || race.Attributs.Vie.Texte("ans") != "14–16 ans" {
		t.Fatalf("fiche incorrecte : %v, %v", race, err)
	}

	groupes, err := api.Groupes(ctx)
	if err != nil || len(groupes) != 1 || groupes[0].NomFrancais() != "Chiens de petite compagnie" {
		t.Fatalf("groupes incorrects : %v, %v", groupes, err)
	}

	if _, err := api.Race(ctx, "inconnue"); !errors.Is(err, ErrRaceIntrouvable) {
		t.Fatalf("404 mal gérée : %v", err)
	}
}

func TestDogAPIIndisponible(t *testing.T) {
	serveur := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer serveur.Close()
	api := NouvelleDogAPI(serveur.URL)
	if _, err := api.Races(context.Background()); err == nil {
		t.Fatal("une erreur HTTP était attendue")
	}
}
