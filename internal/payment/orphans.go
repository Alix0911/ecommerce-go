package payment

import (
	"fmt"
	"log"
	"time"
)

// Un paiement « orphelin » est encaissé chez Stripe sans commande en base : la base
// était en panne au moment de créer la commande, ou la réponse de Stripe est arrivée
// après le délai d'attente du serveur. Faute de commande, on le rembourse.
//
// La base ne peut pas servir de liste des paiements à vérifier : dans ce scénario,
// c'est justement elle qui a échoué. On part donc de la liste des paiements chez Stripe
// et on cherche, pour chacun, une commande qui porte son identifiant (orders.payment_id).
//
// Le délai avant remboursement (refundAfter) vaut 24 h, sauf REFUND_AFTER dans .env :
// le raccourcir (ex. 2m) permet de montrer le remboursement en direct.
const lookBack = 7 * 24 * time.Hour // les paiements plus anciens ne sont plus vérifiés

// RefundOrphans rembourse les paiements de cette application, vieux de refundAfter à 7 jours,
// qui ne sont liés à aucune commande. hasOrder dit si une commande porte ce paiement.
// Renvoie les paiements remboursés.
func (s *Stripe) RefundOrphans(hasOrder func(paymentID string) (bool, error), refundAfter time.Duration, now time.Time) ([]Payment, error) {
	payments, err := s.SucceededPayments(now.Add(-lookBack), now.Add(-refundAfter))
	if err != nil {
		return nil, err
	}

	var refunded []Payment
	for _, p := range payments {
		if p.Refunded {
			continue
		}
		linked, err := hasOrder(p.ID)
		if err != nil {
			// Base injoignable : on ne sait pas si la commande existe, on ne rembourse rien.
			return refunded, err
		}
		if linked {
			continue
		}
		if err := s.Refund(p.ID, "aucune commande créée "+refundAfter.String()+" après le paiement"); err != nil {
			return refunded, err
		}
		refunded = append(refunded, p)
	}
	return refunded, nil
}

// WatchOrphans vérifie les paiements au démarrage, puis 24 fois par délai :
// toutes les heures pour 24 h, toutes les 5 secondes pour 2 minutes.
// Elle ne s'arrête jamais : la lancer dans une goroutine (go stripe.WatchOrphans(...)).
func (s *Stripe) WatchOrphans(hasOrder func(paymentID string) (bool, error), refundAfter time.Duration) {
	checkEvery := refundAfter / 24
	for {
		refunded, err := s.RefundOrphans(hasOrder, refundAfter, time.Now())
		for _, p := range refunded {
			log.Printf("remboursé : %s (panier %s, %d,%02d €), aucune commande %s après le paiement",
				p.ID, p.Basket, p.Amount/100, p.Amount%100, refundAfter)
		}
		if err != nil {
			log.Println("vérification des paiements Stripe :", fmt.Errorf("%w (nouvel essai dans %s)", err, checkEvery))
		}
		time.Sleep(checkEvery)
	}
}
