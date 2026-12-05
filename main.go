package main

import (
	_ "app/domain"
	"app/presentation/bulletins_routes"
	"app/presentation/index"
	"app/presentation/user_routes"
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
)

func main() {
	const host = "localhost:8000"

	var mux *mux.Router = mux.NewRouter()

	mux.PathPrefix("/static/").Handler(http.StripPrefix("/static/", http.FileServer(http.Dir("presentation/static"))))

	user_routes.RegisterRoutes(mux)
	bulletins_routes.RegisterRoutes(mux)
	index.RegisterRoutes(mux)

	http.Handle("/", mux)
	fmt.Printf("Service started at http://%v\n", host)
	http.ListenAndServe(host, mux)
}
