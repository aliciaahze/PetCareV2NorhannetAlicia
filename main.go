package main

import (
	"log"
	"net/http"
	"time"

	"petcarev2/handlers"
)

func main() {
	pages, err := handlers.NouvellesPages("templates")
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", pages.Accueil)
	mux.HandleFunc("/chiens", pages.Chiens)
	mux.HandleFunc("/chien", pages.DetailChien)
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	serveur := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      20 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Println("PETCARE est disponible sur http://localhost:8080")
	log.Fatal(serveur.ListenAndServe())
}
