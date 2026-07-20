package handlers

import (
	"church-app/render"
	"log"
	"net/http"
)

func AboutPage(w http.ResponseWriter, r *http.Request) {
	log.Println("User Visited About Page")
	if err := render.Render(w, "about.html", nil); err != nil {
		log.Println("Internal Server Error")
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}
