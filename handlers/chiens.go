package handlers

import (
	"context"
	"errors"
	"log"
	"net/http"
	"sort"
	"time"

	"petcarev2/models"
	"petcarev2/services"
)

type SourceChiens interface {
	Races(context.Context) ([]models.Race, error)
	Race(context.Context, string) (models.Race, error)
	Groupes(context.Context) ([]models.Groupe, error)
}

type DonneesChiens struct {
	DonneesPage
	Races []models.Race
	Groupes []models.Groupe
	Criteres CriteresChiens
	Niveaux []int
	TaillesPage []int
	Pagination PaginationChiens
}

type DonneesDetailChien struct {
	DonneesPage
	Race models.Race
}

func (p *Pages) autoriserLecture(w http.ResponseWriter, r *http.Request) bool {
	if r.Method == http.MethodGet || r.Method == http.MethodHead {
		return true
	}
	w.Header().Set("Allow", "GET, HEAD")
	p.afficherErreur(w, http.StatusMethodNotAllowed, "Cette action n'est pas autorisée.")
	return false
}

func (p *Pages) Chiens(w http.ResponseWriter, r *http.Request) {
	if !p.autoriserLecture(w, r) {
		return
	}
	ctx, annuler := context.WithTimeout(r.Context(), 15*time.Second)
	defer annuler()

	races, err := p.api.Races(ctx)
	if err != nil {
		log.Printf("Dog API - collection : %v", err)
		p.afficherErreur(w, http.StatusServiceUnavailable, "Le catalogue est momentanément indisponible. Réessayez plus tard.")
		return
	}
	groupes, err := p.api.Groupes(ctx)
	if err != nil {
		log.Printf("Dog API - groupes : %v", err)
		p.afficherErreur(w, http.StatusServiceUnavailable, "Les groupes de races sont momentanément indisponibles.")
		return
	}

	for i := range races {
		associerGroupe(&races[i], groupes)
	}
	sort.Slice(groupes, func(i, j int) bool {
		return groupes[i].NomFrancais() < groupes[j].NomFrancais()
	})
	sort.Slice(races, func(i, j int) bool {
		return races[i].Attributs.Nom < races[j].Attributs.Nom
	})

	criteres := lireCriteresChiens(r.URL.Query())
	resultats := filtrerChiens(races, criteres)
	page, pagination := paginerChiens(resultats, criteres)

	p.afficher(w, p.chiens, http.StatusOK, DonneesChiens{
		DonneesPage: DonneesPage{Titre: "Comprendre son chien", Page: "chiens", StyleChiens: true},
		Races: page,
		Groupes: groupes,
		Criteres: criteres,
		Niveaux: []int{1, 2, 3, 4, 5},
		TaillesPage: []int{10, 20, 30},
		Pagination: pagination,
	})
}

func (p *Pages) DetailChien(w http.ResponseWriter, r *http.Request) {
	if !p.autoriserLecture(w, r) {
		return
	}
	id := r.URL.Query().Get("id")
	if id == "" {
		p.afficherErreur(w, http.StatusBadRequest, "Aucune race n'a été sélectionnée.")
		return
	}
	ctx, annuler := context.WithTimeout(r.Context(), 15*time.Second)
	defer annuler()

	race, err := p.api.Race(ctx, id)
	if errors.Is(err, services.ErrRaceIntrouvable) {
		p.afficherErreur(w, http.StatusNotFound, "Cette race n'existe pas.")
		return
	}
	if err != nil {
		log.Printf("Dog API - fiche : %v", err)
		p.afficherErreur(w, http.StatusServiceUnavailable, "La fiche est momentanément indisponible.")
		return
	}

	groupes, err := p.api.Groupes(ctx)
	if err != nil {
		log.Printf("Dog API - groupe de la fiche : %v", err)
	} else {
		associerGroupe(&race, groupes)
	}

	p.afficher(w, p.detailChien, http.StatusOK, DonneesDetailChien{
		DonneesPage: DonneesPage{Titre: race.Attributs.Nom, Page: "chiens", StyleChiens: true},
		Race: race,
	})
}

func associerGroupe(race *models.Race, groupes []models.Groupe) {
	for _, groupe := range groupes {
		if race.Relations.Groupe.Data.ID == groupe.ID && groupe.ID != "" {
			race.NomGroupe = groupe.NomFrancais()
			return
		}
		for _, reference := range groupe.Relations.Races.Data {
			if reference.ID == race.ID {
				race.Relations.Groupe.Data.ID = groupe.ID
				race.NomGroupe = groupe.NomFrancais()
				return
			}
		}
	}
}
