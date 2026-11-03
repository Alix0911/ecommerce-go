package main

import (
	"log"
	"net/http"
	"os"

	"shop/internal/api"
	"shop/internal/db"
)

func main() {
	database, err := db.Open(envOr("DATABASE_URL", "postgres://shop:shop@localhost:5432/shop?sslmode=disable"))
	if err != nil {
		log.Fatal(err)
	}
	defer database.Close()

	srv := api.New(database)
	port := envOr("PORT", "8080")
	log.Printf("serveur démarré sur http://localhost:%s", port)
	log.Fatal(http.ListenAndServe(":"+port, srv.Routes()))
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
