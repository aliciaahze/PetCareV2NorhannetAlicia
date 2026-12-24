package handlers

import (
	"net/url"
	"strconv"
	"strings"

	"petcarev2/models"
)

type CriteresChiens struct {
	Recherche string
	Groupe string
	Energie int
	Appartement int
	Page int
	ParPage int
}

type PaginationChiens struct {
	Total int
	Page int
	Pages int
	Precedent string
	Suivant string
}

func lireCriteresChiens(valeurs url.Values) CriteresChiens {
	page, _ := strconv.Atoi(valeurs.Get("page"))
	if page < 1 { page = 1 }
	parPage, _ := strconv.Atoi(valeurs.Get("par_page"))
	if parPage != 10 && parPage != 20 && parPage != 30 { parPage = 20 }
	return CriteresChiens{
		Recherche: strings.TrimSpace(valeurs.Get("q")),
		Groupe: valeurs.Get("groupe"),
		Energie: lireNiveau(valeurs.Get("energie")),
		Appartement: lireNiveau(valeurs.Get("appartement")),
		Page: page,
		ParPage: parPage,
	}
}

func lireNiveau(valeur string) int {
	niveau, _ := strconv.Atoi(valeur)
	if niveau < 1 || niveau > 5 { return 0 }
	return niveau
}

func filtrerChiens(races []models.Race, criteres CriteresChiens) []models.Race {
	resultats := make([]models.Race, 0)
	recherche := normaliser(criteres.Recherche)

	for _, race := range races {
		if race.ID == "" || race.Attributs.Nom == "" { continue }
		a := race.Attributs
		texte := normaliser(a.Nom+" "+a.Origine.Pays+" "+strings.Join(a.AutresNoms, " "))
		if recherche != "" && !strings.Contains(texte, recherche) { continue }
		if criteres.Groupe != "" && race.Relations.Groupe.Data.ID != criteres.Groupe { continue }
		if criteres.Energie != 0 && (a.Caracteristiques.Energie == nil || *a.Caracteristiques.Energie != criteres.Energie) { continue }
		if criteres.Appartement != 0 && (a.Caracteristiques.Appartement == nil || *a.Caracteristiques.Appartement != criteres.Appartement) { continue }
		resultats = append(resultats, race)
	}
	return resultats
}

func normaliser(texte string) string {
	texte = strings.ToLower(texte)
	return strings.NewReplacer("é", "e", "è", "e", "ê", "e", "ë", "e", "à", "a", "â", "a", "ä", "a", "ù", "u", "û", "u", "ü", "u", "ô", "o", "ö", "o", "î", "i", "ï", "i", "ç", "c", "œ", "oe").Replace(texte)
}

func paginerChiens(races []models.Race, criteres CriteresChiens) ([]models.Race, PaginationChiens) {
	total := len(races)
	pages := (total + criteres.ParPage - 1) / criteres.ParPage
	if pages < 1 { pages = 1 }
	page := criteres.Page
	if page > pages { page = pages }
	debut := (page - 1) * criteres.ParPage
	fin := debut + criteres.ParPage
	if fin > total { fin = total }
	pagination := PaginationChiens{Total: total, Page: page, Pages: pages}
	if page > 1 { pagination.Precedent = criteres.lien(page - 1) }
	if page < pages { pagination.Suivant = criteres.lien(page + 1) }
	return races[debut:fin], pagination
}

func (c CriteresChiens) lien(page int) string {
	valeurs := url.Values{}
	valeurs.Set("page", strconv.Itoa(page))
	valeurs.Set("par_page", strconv.Itoa(c.ParPage))
	if c.Recherche != "" { valeurs.Set("q", c.Recherche) }
	if c.Groupe != "" { valeurs.Set("groupe", c.Groupe) }
	if c.Energie != 0 { valeurs.Set("energie", strconv.Itoa(c.Energie)) }
	if c.Appartement != 0 { valeurs.Set("appartement", strconv.Itoa(c.Appartement)) }
	return "/chiens?" + valeurs.Encode()
}
