package user_routes

import (
	"net/http"

	"app/domain"
	"app/presentation"
	"errors"

	"github.com/gorilla/mux"
)

func Register(w http.ResponseWriter, r *http.Request) {
	if presentation.IsAutentificated(r) {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	if r.Method == http.MethodGet {
		presentation.Render(w, r, "register.html", presentation.Page{})
		return
	}
	username := r.FormValue("username")
	password := r.FormValue("password")
	email := r.FormValue("email")

	user, err := domain.CreateUser(username, email, password)

	errs := make([]string, 0)
	if errors.Is(err, domain.FieldsAreEmpty) {
		errs = append(errs, "Заполните все поля")
	}
	if errors.Is(err, domain.EmailIsInvalid) {
		errs = append(errs, "Некорректный email")
	}
	if errors.Is(err, domain.PasswordIsLong) {
		errs = append(errs, "Пароль слишком длинный")
	}
	if errors.Is(err, domain.UserWithEmailExist) {
		errs = append(errs, "Пользователь с таким email уже существует")
	}
	if errors.Is(err, domain.UserWithNameExist) {
		errs = append(errs, "Пользователь с таким именем уже существует")
	}
	if err != nil && len(errs) == 0 {
		errs = append(errs, "Не удалось зарегистрироваться")
	}

	if len(errs) > 0 {
		presentation.Render(w, r, "register.html", presentation.Page{Errors: errs})
	} else {
		presentation.LoginUser(w, r, user.Id)
		http.Redirect(w, r, "/account", http.StatusSeeOther)
	}

}

func Login(w http.ResponseWriter, r *http.Request) {
	if presentation.IsAutentificated(r) {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	if r.Method == http.MethodGet {
		presentation.Render(w, r, "login.html", presentation.Page{})
		return
	}
	username := r.FormValue("username")
	password := r.FormValue("password")

	user := domain.GetUserByName(username)

	errs := make([]string, 0)
	if user == nil {
		errs = append(errs, "Пользователь не существует")
	} else if !domain.CheckPassword([]byte(password), []byte(user.PasswordHash)) {
		errs = append(errs, "Неверный пароль")
	}
	if len(errs) > 0 {
		presentation.Render(w, r, "login.html", presentation.Page{Errors: errs})
	} else {
		presentation.LoginUser(w, r, user.Id)
		http.Redirect(w, r, "/account", http.StatusSeeOther)
	}

}

func Logout(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		presentation.Render(w, r, "logout.html", presentation.Page{})
		return
	}
	presentation.LogoutUser(w, r)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func Account(w http.ResponseWriter, r *http.Request) {
	presentation.Render(w, r, "account.html", presentation.Page{})
}

func RegisterRoutes(handler *mux.Router) {
	router := handler.NewRoute().Subrouter()
	router.Use(presentation.RequireLogin)
	router.HandleFunc("/account", Account).Methods("GET", "POST")
	router.HandleFunc("/logout", Logout).Methods("GET", "POST")

	handler.HandleFunc("/register", Register).Methods("GET", "POST")
	handler.HandleFunc("/login", Login).Methods("GET", "POST")

}
