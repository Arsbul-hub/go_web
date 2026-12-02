package user_routes

import (
	_ "fmt"
	"net/http"

	"app/domain"
	_ "app/domain"
	"errors"
	"html/template"

	"github.com/gorilla/mux"
)

type Errors struct {
	Errors []string
}

func Register(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		http.ServeFile(w, r, "presentation/templates/register.html")
		return
	}
	username := r.FormValue("username")
	password := r.FormValue("password")
	email := r.FormValue("email")

	err := domain.CreateUser(username, email, password)
	if err == nil {
		http.Redirect(w, r, "/account", http.StatusSeeOther)
	}
	errs := Errors{}

	if errors.Is(err, domain.PasswordIsLong) {
		errs.Errors = append(errs.Errors, "Пароль слишком длинный")
	}
	if errors.Is(err, domain.UserWithEmailExist) {
		errs.Errors = append(errs.Errors, "Пользователь с таким email уже существует")
	}
	// fmt.Println(errs)
	tmpl, _ := template.ParseFiles("presentation/templates/register.html")
	tmpl.Execute(w, errs)

}

func Login(w http.ResponseWriter, r *http.Request) {

	http.ServeFile(w, r, "presentation/templates/login.html")
}

func Account(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "presentation/templates/account.html")
}

func RegisterRoutes(handler *mux.Router) {
	handler.HandleFunc("/register", Register).Methods("GET", "POST")
	handler.HandleFunc("/login", Login).Methods("GET", "POST")
	handler.HandleFunc("/account", Login).Methods("GET", "POST")
}
