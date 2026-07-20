package handlers

import (
	"church-app/render"
	"log"
	"net/http"
)

func MinistriesPage(w http.ResponseWriter, r *http.Request) {
	log.Println("User Visited Ministries Page")
	if err := render.Render(w, "ministries.html", nil); err != nil {
		log.Println("Internal Server Error")
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}
