package user_routes

import (
	"net/http"

	_ "app/domain"

	"github.com/gorilla/mux"
)

func Register(w http.ResponseWriter, r *http.Request) {

}

func Login(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "presentation/templates/login.html")
}

func RegisterRoutes(handler *mux.Router) {
	handler.HandleFunc("/register", Register).Methods("GET", "POST")
	handler.HandleFunc("/login", Login).Methods("GET", "POST")
}
