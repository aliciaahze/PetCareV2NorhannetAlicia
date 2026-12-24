package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"petcarev2/models"
)

var ErrRaceIntrouvable = errors.New("race introuvable")

type DogAPI struct {
	baseURL string
	client *http.Client
}

func NouvelleDogAPI(baseURL string) *DogAPI {
	return &DogAPI{
		baseURL: strings.TrimRight(baseURL, "/"),
		client: &http.Client{Timeout: 8 * time.Second},
	}
}

type pagination struct {
	Pagination struct {
		Suivante int `json:"next"`
	} `json:"pagination"`
}

func (a *DogAPI) lire(ctx context.Context, chemin string, destination any) error {
	requete, err := http.NewRequestWithContext(ctx, http.MethodGet, a.baseURL+chemin, nil)
	if err != nil {
		return err
	}
	requete.Header.Set("Accept", "application/json")
	requete.Header.Set("User-Agent", "PETCARE/2.0 (Projet etudiant Ynov)")

	reponse, err := a.client.Do(requete)
	if err != nil {
		return err
	}
	defer reponse.Body.Close()

	if reponse.StatusCode == http.StatusNotFound {
		return ErrRaceIntrouvable
	}
	if reponse.StatusCode != http.StatusOK {
		return fmt.Errorf("Dog API : HTTP %d", reponse.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(reponse.Body, 32<<20)).Decode(destination)
}

func (a *DogAPI) Races(ctx context.Context) ([]models.Race, error) {
	var races []models.Race
	for page := 1; page <= 20; page++ {
		var reponse struct {
			Data []models.Race `json:"data"`
			Meta pagination `json:"meta"`
		}
		chemin := fmt.Sprintf("/breeds?page%%5Bsize%%5D=1000&page%%5Bnumber%%5D=%d", page)
		if err := a.lire(ctx, chemin, &reponse); err != nil {
			return nil, err
		}
		if reponse.Data == nil {
			return nil, errors.New("réponse de collection invalide")
		}
		races = append(races, reponse.Data...)
		if reponse.Meta.Pagination.Suivante == 0 {
			return races, nil
		}
		if reponse.Meta.Pagination.Suivante != page+1 {
			return nil, errors.New("pagination API incohérente")
		}
	}
	return nil, errors.New("limite de récupération API dépassée")
}

func (a *DogAPI) Race(ctx context.Context, id string) (models.Race, error) {
	var reponse struct {
		Data models.Race `json:"data"`
	}
	if id == "" || strings.ContainsAny(id, "/\\") || id == "." || id == ".." {
		return models.Race{}, ErrRaceIntrouvable
	}
	if err := a.lire(ctx, "/breeds/"+url.PathEscape(id), &reponse); err != nil {
		return models.Race{}, err
	}
	if reponse.Data.ID != id || reponse.Data.Attributs.Nom == "" {
		return models.Race{}, errors.New("réponse de race invalide")
	}
	return reponse.Data, nil
}

func (a *DogAPI) Groupes(ctx context.Context) ([]models.Groupe, error) {
	var reponse struct {
		Data []models.Groupe `json:"data"`
	}
	if err := a.lire(ctx, "/groups", &reponse); err != nil {
		return nil, err
	}
	if reponse.Data == nil {
		return nil, errors.New("réponse de groupes invalide")
	}
	return reponse.Data, nil
}
