package handlers

import (
	"church-app/render"
	"log"
	"net/http"
)

func HomePage(w http.ResponseWriter, r *http.Request) {
	log.Println("User Visited Home Page")
	if err := render.Render(w, "home.html", nil); err != nil {
		log.Println("Internal server error")
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

}
