package presentation

import (
	"app/domain"
	"html/template"
	"net/http"
)

type Page struct {
	Authenticated bool
	Admin         bool
	Username      string
	Email         string
	Errors        []string
}

func Render(w http.ResponseWriter, r *http.Request, name string, page Page) {
	if IsAutentificated(r) {
		user := domain.GetUser(GetUserId(r))
		if user != nil {
			page.Authenticated = true
			page.Admin = user.Admin
			page.Username = user.Username
			page.Email = user.Email
		}
	}
	tmpl, err := template.ParseFiles("presentation/templates/layout.html", "presentation/templates/"+name)
	if err != nil {
		http.Error(w, "Ошибка шаблона", http.StatusInternalServerError)
		return
	}
	err = tmpl.ExecuteTemplate(w, "layout", page)
	if err != nil {
		http.Error(w, "Ошибка шаблона", http.StatusInternalServerError)
	}
}
