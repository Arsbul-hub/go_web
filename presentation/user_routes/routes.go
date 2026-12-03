package user_routes

import (
	"fmt"
	_ "fmt"
	"net/http"

	"app/domain"
	_ "app/domain"
	"app/presentation"
	"errors"
	"html/template"

	"github.com/gorilla/mux"
)

type Errors struct {
	Errors []string
}

func Register(w http.ResponseWriter, r *http.Request) {
	if presentation.IsAutentificated(r) {
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
	if r.Method == http.MethodGet {
		http.ServeFile(w, r, "presentation/templates/register.html")
		return
	}
	username := r.FormValue("username")
	password := r.FormValue("password")
	email := r.FormValue("email")

	user, err := domain.CreateUser(username, email, password)

	errs := Errors{}
	errs.Errors = make([]string, 0)
	if errors.Is(err, domain.PasswordIsLong) {
		errs.Errors = append(errs.Errors, "Пароль слишком длинный")
	}
	if errors.Is(err, domain.UserWithEmailExist) {
		errs.Errors = append(errs.Errors, "Пользователь с таким email уже существует")
	}
	// fmt.Println(errs)

	if len(errs.Errors) > 0 {
		tmpl, _ := template.ParseFiles("presentation/templates/register.html")
		tmpl.Execute(w, errs)
	} else {
		presentation.LoginUser(w, r, user.Id)
		http.Redirect(w, r, "/account", http.StatusSeeOther)
	}

}

func Login(w http.ResponseWriter, r *http.Request) {
	fmt.Println(presentation.IsAutentificated(r))
	if presentation.IsAutentificated(r) {
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
	if r.Method == http.MethodGet {
		http.ServeFile(w, r, "presentation/templates/login.html")
		return
	}
	username := r.FormValue("username")
	password := r.FormValue("password")

	user := domain.GetUserByName(username)

	errs := Errors{}
	errs.Errors = make([]string, 0)
	if user == nil {
		errs.Errors = append(errs.Errors, "Пользователь не существует")
	} else if !domain.CheckPassword([]byte(password), []byte(user.PasswordHash)) {
		errs.Errors = append(errs.Errors, "Неверный пароль")
	}
	// fmt.Println(errs)
	if len(errs.Errors) > 0 {
		tmpl, _ := template.ParseFiles("presentation/templates/login.html")
		tmpl.Execute(w, errs)
	} else {
		presentation.LoginUser(w, r, user.Id)
		http.Redirect(w, r, "/account", http.StatusSeeOther)
	}

}

func Account(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "presentation/templates/account.html")
}

func RegisterRoutes(handler *mux.Router) {
	router := handler.NewRoute().Subrouter()
	router.Use(presentation.RequireLogin)
	router.HandleFunc("/account", Account).Methods("GET", "POST")

	handler.HandleFunc("/register", Register).Methods("GET", "POST")
	handler.HandleFunc("/login", Login).Methods("GET", "POST")

}
