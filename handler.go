package main

import (
	"log"
	"net/http"
)

func homePage(w http.ResponseWriter, r *http.Request) {
	// checking the url
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	// checking method 
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed!", http.StatusMethodNotAllowed)
		return
	}
	log.Println("User Visited Home Page")
	Tmpl.ExecuteTemplate(w, "home.html", nil)

}
func aboutPage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	log.Println("user Visited About")
	Tmpl.ExecuteTemplate(w, "about.html", nil)
}
func contactPage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	log.Println("User Visited Contact")
	Tmpl.ExecuteTemplate(w, "contact.html", nil)
}
func ministriesPage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	log.Println("User Visited Ministries")
	Tmpl.ExecuteTemplate(w, "ministry.html", nil)
}