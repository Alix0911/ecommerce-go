package main

import (
	"log"
	"net/http"

	"shop/internal/api"
	"shop/internal/db"
)

func main() {
	database, err := db.Open("shop.db")
	if err != nil {
		log.Fatal(err)
	}
	defer database.Close()

	srv := api.New(database)
	log.Println("serveur démarré sur http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", srv.Routes()))
}
