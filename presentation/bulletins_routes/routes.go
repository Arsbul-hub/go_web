package bulletins_routes

import (
	"net/http"
	_"gorm.io/gorm"
	"github.com/gorilla/mux"
)

func AddBulletin(w http.ResponseWriter, r *http.Request) {

}

func EditBulletin(w http.ResponseWriter, r *http.Request) {

}
func DeleteBulletin(w http.ResponseWriter, r *http.Request) {

}
func GetBulletin(w http.ResponseWriter, r *http.Request) {

}

func RegisterRoutes(handler *mux.Router) {
	handler.HandleFunc("/edit_bulletin", EditBulletin).Methods("POST")
	handler.HandleFunc("/delete_bulletin", DeleteBulletin).Methods("DELETE")
	handler.HandleFunc("/get_bulletin", GetBulletin).Methods("GET")
	handler.HandleFunc("/add_bulletin", AddBulletin).Methods("POST")
}
