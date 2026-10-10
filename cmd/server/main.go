package main

import (
	"log"

	"shop/internal/db"
)

func main() {
	database, err := db.Open("shop.db")
	if err != nil {
		log.Fatal(err)
	}
	defer database.Close()
	log.Println("base OK")
}