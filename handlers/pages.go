package handlers

import (
	"bytes"
	"html/template"
	"log"
	"net/http"
	"path/filepath"
)

type DonneesPage struct {
	Titre        string
	Page         string
	Code         int
	Message      string
	StyleAccueil bool
}

type Pages struct {
	accueil *template.Template
	erreur  *template.Template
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

	return &Pages{accueil: accueil, erreur: erreur}, nil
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

func (p *Pages) afficher(w http.ResponseWriter, tmpl *template.Template, code int, donnees DonneesPage) {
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
