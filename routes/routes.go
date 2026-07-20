package routes

import (
	"net/http"
	"church-app/handlers"
	"church-app/middleware"
)
func RegisterRoutes() {
	http.Handle(
		"/static/",
		http.StripPrefix(
			"/static/",
			http.FileServer(http.Dir("static")),
		),
	)
	http.HandleFunc("/", middleware.MethodPath("/", middleware.OnlyGet(handlers.HomePage)))
	http.HandleFunc("/about", middleware.MethodPath("/", middleware.OnlyGet(handlers.AboutPage)))
	http.HandleFunc("/contact", middleware.MethodPath("/", middleware.OnlyGet(handlers.ContactPage)))
	http.HandleFunc("/ministries", middleware.MethodPath("/", middleware.OnlyGet( handlers.MinistriesPage)))
}