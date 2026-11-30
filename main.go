package main

import (
	"fmt"
	"net/http"
)

func main() {

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "Доска объявлений")
	})
	http.HandleFunc("/contacts", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "Контакты") // temp
	})
	fmt.Println("Service started")
	http.ListenAndServe("localhost:8181", nil)
}
