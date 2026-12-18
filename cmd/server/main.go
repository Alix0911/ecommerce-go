package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"shop/internal/api"
	"shop/internal/db"
	"shop/internal/payment"
	"shop/internal/store"
)

func main() {
	database, err := db.Open(envOr("DATABASE_URL", "postgres://shop:shop@localhost:5432/shop?sslmode=disable"))
	if err != nil {
		log.Fatal(err)
	}
	defer database.Close()

	// Sans clé, le serveur démarre quand même : seul le paiement est refusé.
	var stripe *payment.Stripe
	if key := os.Getenv("STRIPE_SECRET_KEY"); key == "" {
		log.Println("attention : STRIPE_SECRET_KEY n'est pas définie, le paiement est désactivé")
	} else if stripe, err = payment.NewStripe(key); err != nil {
		log.Fatal(err)
	} else {
		// Rembourse les paiements restés sans commande plus de REFUND_AFTER (24 h par défaut).
		refundAfter, err := time.ParseDuration(envOr("REFUND_AFTER", "24h"))
		if err != nil || refundAfter < time.Minute {
			log.Fatal("REFUND_AFTER doit être une durée d'au moins 1 minute (ex. 24h, 2m)")
		}
		go stripe.WatchOrphans(func(paymentID string) (bool, error) {
			return store.HasOrderForPayment(database, paymentID)
		}, refundAfter)
	}

	srv := api.New(database, stripe)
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
