package middleware

import (
	"net/http"
	"log"
)

func MethodPath(path string, next http.HandlerFunc) http.HandlerFunc {
	return  func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			log.Printf("%s %s", r.Method, r.URL )
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return 
		}
		next(w,r)
	}
}