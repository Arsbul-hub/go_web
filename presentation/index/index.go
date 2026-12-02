package index

import (
	"net/http"

	"github.com/gorilla/mux"
)

func Index(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "presentation/templates/index.html")
}

func RegisterRoutes(handler *mux.Router) {
	handler.HandleFunc("/", Index).Methods("GET", "POST")

}
