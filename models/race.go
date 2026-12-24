package models

import (
	"fmt"
	"strings"
)

type Intervalle struct {
	Min *float64 `json:"min"`
	Max *float64 `json:"max"`
}

func (i Intervalle) Texte(unite string) string {
	switch {
	case i.Min != nil && i.Max != nil && *i.Min == *i.Max:
		return fmt.Sprintf("%g %s", *i.Min, unite)
	case i.Min != nil && i.Max != nil:
		return fmt.Sprintf("%g–%g %s", *i.Min, *i.Max, unite)
	case i.Min != nil:
		return fmt.Sprintf("À partir de %g %s", *i.Min, unite)
	case i.Max != nil:
		return fmt.Sprintf("Jusqu'à %g %s", *i.Max, unite)
	default:
		return "Non renseigné"
	}
}

type Origine struct {
	Pays string `json:"country"`
	Region string `json:"region"`
	Epoque string `json:"era"`
}

type Pelage struct {
	Type string `json:"type"`
	Longueur string `json:"length"`
	Couleurs []string `json:"colors"`
}

type Caracteristiques struct {
	Energie *int `json:"energy"`
	Education *int `json:"trainability"`
	Aboiements *int `json:"barking"`
	Toilettage *int `json:"grooming"`
	PertePoils *int `json:"shedding"`
	Bave *int `json:"drooling"`
	Enfants *int `json:"good_with_children"`
	Chiens *int `json:"good_with_dogs"`
	Inconnus *int `json:"good_with_strangers"`
	Appartement *int `json:"apartment_friendly"`
	ActiviteMinutes *int `json:"exercise_minutes"`
	Temperament []string `json:"temperament"`
}

type Indicateur struct {
	Nom string
	Valeur int
}

func (c Caracteristiques) Indicateurs() []Indicateur {
	valeurs := []struct {
		nom string
		nombre *int
	}{
		{"Niveau d'énergie", c.Energie},
		{"Adaptation à la vie en appartement", c.Appartement},
		{"Facilité d'éducation", c.Education},
		{"Besoins de toilettage", c.Toilettage},
		{"Perte de poils", c.PertePoils},
		{"Aboiements", c.Aboiements},
		{"Sociabilité avec les chiens", c.Chiens},
		{"Sociabilité avec les inconnus", c.Inconnus},
		{"Sociabilité avec les enfants", c.Enfants},
		{"Tendance à baver", c.Bave},
	}
	var resultat []Indicateur
	for _, v := range valeurs {
		if v.nombre != nil && *v.nombre >= 1 && *v.nombre <= 5 {
			resultat = append(resultat, Indicateur{Nom: v.nom, Valeur: *v.nombre})
		}
	}
	return resultat
}

type Source struct {
	Titre string `json:"title"`
	URL string `json:"url"`
}

type Attribution struct {
	Auteur string `json:"author"`
	Licence string `json:"license"`
	URLLicence string `json:"license_url"`
	URLSource string `json:"source_url"`
}

type PhotoRace struct {
	URL string `json:"url"`
	Miniature string `json:"thumb"`
	Moyenne string `json:"medium"`
	Grande string `json:"large"`
	Attribution Attribution `json:"attribution"`
}

func (p PhotoRace) Affichage() string {
	for _, adresse := range []string{p.Moyenne, p.Grande, p.URL, p.Miniature} {
		if strings.HasPrefix(adresse, "https://") {
			return adresse
		}
	}
	return ""
}

type AttributsRace struct {
	Nom string `json:"name"`
	Description string `json:"description"`
	Vie Intervalle `json:"life"`
	PoidsMale Intervalle `json:"male_weight"`
	PoidsFemelle Intervalle `json:"female_weight"`
	TailleMale Intervalle `json:"male_height"`
	TailleFemelle Intervalle `json:"female_height"`
	Origine Origine `json:"origin"`
	Pelage Pelage `json:"coat"`
	Caracteristiques Caracteristiques `json:"traits"`
	AutresNoms []string `json:"other_names"`
	Sources []Source `json:"sources"`
	Photos []PhotoRace `json:"images"`
}

type Reference struct {
	ID string `json:"id"`
	Type string `json:"type"`
}

type Race struct {
	ID string `json:"id"`
	Attributs AttributsRace `json:"attributes"`
	Relations struct {
		Groupe struct {
			Data Reference `json:"data"`
		} `json:"group"`
	} `json:"relationships"`
	NomGroupe string `json:"-"`
}

func (r Race) Photo() *PhotoRace {
	for i := range r.Attributs.Photos {
		p := &r.Attributs.Photos[i]
		if p.Affichage() != "" && p.Attribution.Auteur != "" && p.Attribution.Licence != "" && p.Attribution.URLSource != "" && p.Attribution.URLLicence != "" {
			return p
		}
	}
	return nil
}

type Groupe struct {
	ID string `json:"id"`
	Attributs struct {
		Nom string `json:"name"`
	} `json:"attributes"`
	Relations struct {
		Races struct {
			Data []Reference `json:"data"`
		} `json:"breeds"`
	} `json:"relationships"`
}

func (g Groupe) NomFrancais() string {
	traductions := map[string]string{
		"Foundation Stock Service": "Races en cours de reconnaissance (FSS)",
		"Herding Group": "Chiens de berger",
		"Hound Group": "Chiens courants et lévriers",
		"Miscellaneous Class": "Classe diverse",
		"Non-Sporting Group": "Chiens non sportifs",
		"Sporting Group": "Chiens de chasse sportifs",
		"Terrier Group": "Terriers",
		"Toy Group": "Chiens de petite compagnie",
		"Working Group": "Chiens de travail",
	}
	if nom, ok := traductions[g.Attributs.Nom]; ok {
		return nom
	}
	return g.Attributs.Nom
}
