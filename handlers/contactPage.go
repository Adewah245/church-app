package handlers

import (
	"church-app/render"
	"log"
	"net/http"
)

func ContactPage(w http.ResponseWriter, r *http.Request) {
	log.Println("User Visited Contact Page")
	if err := render.Render(w, "contact.html", nil); err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		log.Println("Internal Server Error")
		return
	}
}
