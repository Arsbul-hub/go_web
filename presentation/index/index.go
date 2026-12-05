package index

import (
	"app/presentation"
	"net/http"

	"github.com/gorilla/mux"
)

func Index(w http.ResponseWriter, r *http.Request) {
	presentation.Render(w, r, "index.html", presentation.Page{})
}

func RegisterRoutes(handler *mux.Router) {
	handler.HandleFunc("/", Index).Methods("GET", "POST")

}
