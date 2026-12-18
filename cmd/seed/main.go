package main

import (
	"database/sql"
	"errors"
	"log"
	"os"

	"golang.org/x/crypto/bcrypt"

	"shop/internal/db"
	"shop/internal/store"
)

func main() {
	database, err := db.Open(envOr("DATABASE_URL", "postgres://shop:shop@localhost:5432/shop?sslmode=disable"))
	if err != nil {
		log.Fatal(err)
	}
	defer database.Close()

	// Les mots de passe viennent de l'environnement (.env) : sur le serveur en ligne, ils
	// ne doivent pas être ceux de démo, publiés dans le README. Le seed ne recrée jamais
	// un compte existant : il faut les choisir avant le premier lancement.
	seedUser(database, "admin@shop.fr", envOr("SEED_ADMIN_PASSWORD", "admin1234"), "admin")
	seedUser(database, "client@shop.fr", envOr("SEED_CLIENT_PASSWORD", "client1234"), "client")
	seedProducts(database)
}

func seedUser(database *sql.DB, email, password, role string) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Fatal(err)
	}
	_, err = store.CreateUserWithRole(database, email, string(hash), role, true)
	if errors.Is(err, store.ErrEmailTaken) {
		log.Printf("%s existe déjà, ignoré", email)
		return
	}
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("compte %s créé : %s", role, email) // pas le mot de passe : les logs sont lisibles par d'autres
}

func seedProducts(database *sql.DB) {
	n, err := store.CountProducts(database)
	if err != nil {
		log.Fatal(err)
	}
	if n > 0 {
		log.Printf("%d produits déjà présents, ignoré", n)
		return
	}

	products := []struct {
		name, description, category string
		priceHT, vatRate            int64
	}{
		{"Clavier mécanique", "Switchs rouges, rétroéclairage RGB", "Informatique", 7999, 20},
		{"Souris sans fil", "Ergonomique, 6 boutons", "Informatique", 2499, 20},
		{"Écran 27 pouces", "Dalle IPS, 2560x1440, 144 Hz", "Informatique", 24999, 20},
		{"Casque audio", "Réduction de bruit active", "Audio", 14999, 20},
		{"Enceinte Bluetooth", "Étanche, 12 h d'autonomie", "Audio", 4999, 20},
		{"Apprendre le Go", "Le langage Go de A à Z", "Livres", 3500, 5},
		{"Algorithmique", "Les bases des structures de données", "Livres", 4200, 5},
		{"Café en grains 1 kg", "Arabica d'Éthiopie", "Épicerie", 1890, 5},
		{"Thé vert 100 g", "Sencha du Japon", "Épicerie", 850, 5},
		{"Sac à dos", "Compartiment ordinateur 15 pouces", "Accessoires", 5999, 20},
	}

	for _, p := range products {
		if _, err := store.CreateProduct(database, p.name, p.description, p.category, p.priceHT, p.vatRate); err != nil {
			log.Fatal(err)
		}
	}
	log.Printf("%d produits créés", len(products))
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
