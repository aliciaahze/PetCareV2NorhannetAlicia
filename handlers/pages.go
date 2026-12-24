package handlers

import (
	"bytes"
	"html/template"
	"log"
	"net/http"
	"path/filepath"

	"petcarev2/services"
)

type DonneesPage struct {
	Titre        string
	Page         string
	Code         int
	Message      string
	StyleAccueil bool
	StyleChiens  bool
}

type Pages struct {
	accueil *template.Template
	erreur  *template.Template
	chiens  *template.Template
	detailChien *template.Template
	api SourceChiens
}

func NouvellesPages(dossier string) (*Pages, error) {
	layout := filepath.Join(dossier, "layout.html")

	accueil, err := template.ParseFiles(layout, filepath.Join(dossier, "accueil.html"))
	if err != nil {
		return nil, err
	}

	erreur, err := template.ParseFiles(layout, filepath.Join(dossier, "erreur.html"))
	if err != nil {
		return nil, err
	}

	chiens, err := template.ParseFiles(layout, filepath.Join(dossier, "chiens.html"))
	if err != nil {
		return nil, err
	}

	detail, err := template.ParseFiles(layout, filepath.Join(dossier, "detail_chien.html"))
	if err != nil {
		return nil, err
	}

	return &Pages{
		accueil: accueil,
		erreur: erreur,
		chiens: chiens,
		detailChien: detail,
		api: services.NouvelleDogAPI("https://dogapi.dog/api/v2"),
	}, nil
}

func (p *Pages) Accueil(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		p.afficherErreur(w, http.StatusNotFound, "Cette page n'existe pas.")
		return
	}

	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		p.afficherErreur(w, http.StatusMethodNotAllowed, "Cette action n'est pas autorisée.")
		return
	}

	p.afficher(w, p.accueil, http.StatusOK, DonneesPage{
		Titre:        "Accueil",
		Page:         "accueil",
		StyleAccueil: true,
	})
}

func (p *Pages) afficherErreur(w http.ResponseWriter, code int, message string) {
	p.afficher(w, p.erreur, code, DonneesPage{
		Titre:   "Erreur",
		Code:    code,
		Message: message,
	})
}

func (p *Pages) afficher(w http.ResponseWriter, tmpl *template.Template, code int, donnees any) {
	var contenu bytes.Buffer
	if err := tmpl.ExecuteTemplate(&contenu, "layout", donnees); err != nil {
		log.Printf("Erreur de template : %v", err)
		http.Error(w, "Erreur d'affichage de la page.", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(code)
	if _, err := w.Write(contenu.Bytes()); err != nil {
		log.Printf("Erreur de réponse : %v", err)
	}
}
