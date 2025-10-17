package main

import (
	"axel/database"
	handler "axel/handlers"
	"fmt"
	"net/http"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Welcome to Axel")
	})

	database.ConnectDB()
	database.CreateTable()
	handler.InitSchoolHandler()

	http.HandleFunc("/schools", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			handler.CreatSchoolHandler(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})
	http.ListenAndServe(":9900", nil)
}
