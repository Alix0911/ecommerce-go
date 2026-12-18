package api

import (
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"shop/internal/payment"
	"shop/internal/store"
)

// orderStatuses : les statuts possibles (même liste que la contrainte CHECK du schéma).
var orderStatuses = map[string]bool{
	"pending": true, "paid": true, "shipping": true, "delivered": true, "cancelled": true,
}

// checkStatus valide le statut et la raison, et renvoie la raison à enregistrer :
// nil sauf pour une commande annulée, où elle est obligatoire.
func checkStatus(w http.ResponseWriter, status, reason string) (*string, bool) {
	if !orderStatuses[status] {
		writeError(w, http.StatusBadRequest, "statut invalide")
		return nil, false
	}
	if status != "cancelled" {
		return nil, true
	}
	reason = strings.TrimSpace(reason)
	if reason == "" {
		writeError(w, http.StatusBadRequest, "une commande annulée doit avoir une raison")
		return nil, false
	}
	return &reason, true
}

// ---------------------------------------------------------------------------
// Client : payer son panier, voir ses commandes
// ---------------------------------------------------------------------------

type payRequest struct {
	CardNumber string `json:"card_number"`
	Expiry     string `json:"expiry"` // MM/AA
	CVC        string `json:"cvc"`
}

func (s *Server) handlePayBasket(w http.ResponseWriter, r *http.Request) {
	var req payRequest
	if err := readJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "JSON invalide")
		return
	}
	card, err := payment.ParseCard(req.CardNumber, req.Expiry, req.CVC, time.Now())
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	b := s.openBasket(w, r)
	if b == nil {
		return
	}
	if err := store.LoadBasketItems(s.db, b); err != nil {
		log.Println("pay load basket:", err)
		writeError(w, http.StatusInternalServerError, "erreur interne")
		return
	}
	if len(b.Items) == 0 {
		writeError(w, http.StatusBadRequest, "le panier est vide")
		return
	}

	if s.stripe == nil {
		writeError(w, http.StatusServiceUnavailable, "paiement indisponible : STRIPE_SECRET_KEY n'est pas configurée sur le serveur")
		return
	}
	paymentID, err := s.stripe.Charge(b.TotalTTC, card.PaymentMethod, b.Ref)
	var declined *payment.DeclinedError
	if errors.As(err, &declined) {
		writeError(w, http.StatusPaymentRequired, "paiement refusé : "+declined.Message)
		return
	}
	if err != nil {
		log.Println("pay stripe:", err)
		writeError(w, http.StatusBadGateway, "le service de paiement ne répond pas, réessayez")
		return
	}

	ref, err := store.CreateOrderFromBasket(s.db, b.ID, currentUser(r).ID, card.Last4, paymentID)
	if err != nil {
		// Cas rare : l'argent est encaissé chez Stripe sans commande en base.
		// Il sera remboursé automatiquement après 24 h (voir payment.WatchOrphans).
		log.Printf("pay: paiement %s encaissé pour %s mais commande non créée : %v", paymentID, b.Ref, err)
		writeError(w, http.StatusInternalServerError, "erreur interne")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"ref": ref})
}

func (s *Server) handleMyOrders(w http.ResponseWriter, r *http.Request) {
	orders, err := store.ListOrders(s.db, currentUser(r).ID)
	if err != nil {
		log.Println("my orders:", err)
		writeError(w, http.StatusInternalServerError, "erreur interne")
		return
	}
	writeJSON(w, http.StatusOK, orders)
}

// ---------------------------------------------------------------------------
// Admin : toutes les commandes, création pour un client, changement de statut
// ---------------------------------------------------------------------------

func (s *Server) handleListOrders(w http.ResponseWriter, r *http.Request) {
	orders, err := store.ListOrders(s.db, 0)
	if err != nil {
		log.Println("list orders:", err)
		writeError(w, http.StatusInternalServerError, "erreur interne")
		return
	}
	writeJSON(w, http.StatusOK, orders)
}

type createOrderRequest struct {
	UserID int64  `json:"user_id"`
	Status string `json:"status"`
	Reason string `json:"reason"`
	Items  []struct {
		ProductRef string `json:"product_ref"`
		Quantity   int64  `json:"quantity"`
	} `json:"items"`
}

func (s *Server) handleCreateOrder(w http.ResponseWriter, r *http.Request) {
	var req createOrderRequest
	if err := readJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "JSON invalide")
		return
	}
	reason, ok := checkStatus(w, req.Status, req.Reason)
	if !ok {
		return
	}
	if len(req.Items) == 0 {
		writeError(w, http.StatusBadRequest, "une commande doit contenir au moins un produit")
		return
	}

	// Un même produit cité deux fois : on additionne les quantités
	// (la clé primaire de order_items interdit deux lignes pour un même produit).
	var lines []store.OrderLine
	index := map[string]int{}
	for _, it := range req.Items {
		if it.Quantity <= 0 || it.Quantity > maxQuantity {
			writeError(w, http.StatusBadRequest, "la quantité doit être comprise entre 1 et 999")
			return
		}
		if i, seen := index[it.ProductRef]; seen {
			lines[i].Quantity += it.Quantity
			continue
		}
		index[it.ProductRef] = len(lines)
		lines = append(lines, store.OrderLine{ProductRef: it.ProductRef, Quantity: it.Quantity})
	}

	ref, err := store.CreateOrder(s.db, req.UserID, req.Status, reason, lines)
	if errors.Is(err, store.ErrUnknownUser) || errors.Is(err, store.ErrUnknownProduct) {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		log.Println("create order:", err)
		writeError(w, http.StatusInternalServerError, "erreur interne")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"ref": ref})
}

type statusRequest struct {
	Status string `json:"status"`
	Reason string `json:"reason"`
}

// handleUpdateOrderStatus change le statut. Annuler une commande payée par carte la
// rembourse aussitôt chez Stripe ; si le remboursement échoue, elle n'est pas annulée.
// Une commande remboursée garde ensuite le statut « annulé » : l'argent est rendu.
func (s *Server) handleUpdateOrderStatus(w http.ResponseWriter, r *http.Request) {
	var req statusRequest
	if err := readJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "JSON invalide")
		return
	}
	reason, ok := checkStatus(w, req.Status, req.Reason)
	if !ok {
		return
	}

	ref := r.PathValue("ref")
	pay, err := store.GetOrderPayment(s.db, ref)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "commande introuvable")
		return
	}
	if err != nil {
		log.Println("order payment:", err)
		writeError(w, http.StatusInternalServerError, "erreur interne")
		return
	}
	if pay.Refunded {
		writeError(w, http.StatusConflict, "commande remboursée : son statut ne peut plus changer")
		return
	}

	refunded := false
	if req.Status == "cancelled" && pay.PaymentID != "" {
		if s.stripe == nil {
			writeError(w, http.StatusServiceUnavailable, "remboursement impossible : STRIPE_SECRET_KEY n'est pas configurée sur le serveur")
			return
		}
		if err := s.stripe.Refund(pay.PaymentID, "commande "+ref+" annulée : "+*reason); err != nil {
			log.Printf("refund %s (%s): %v", ref, pay.PaymentID, err)
			writeError(w, http.StatusBadGateway, "le remboursement a échoué, la commande n'est pas annulée")
			return
		}
		log.Printf("remboursé : %s (commande %s, %d,%02d €), annulée par un admin",
			pay.PaymentID, ref, pay.TotalTTC/100, pay.TotalTTC%100)
		refunded = true
	}

	// Si cette écriture échoue après le remboursement, une nouvelle annulation
	// le refera sans double débit (Refund considère « déjà remboursé » comme un succès).
	found, err := store.UpdateOrderStatus(s.db, ref, req.Status, reason, refunded)
	if err != nil {
		log.Println("update order status:", err)
		writeError(w, http.StatusInternalServerError, "erreur interne")
		return
	}
	if !found {
		writeError(w, http.StatusNotFound, "commande introuvable")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleDeleteOrder supprime une commande. Si elle était payée et pas remboursée,
// son paiement n'est plus lié à aucune commande : il sera remboursé automatiquement
// après REFUND_AFTER (voir payment.WatchOrphans).
func (s *Server) handleDeleteOrder(w http.ResponseWriter, r *http.Request) {
	found, err := store.DeleteOrder(s.db, r.PathValue("ref"))
	if err != nil {
		log.Println("delete order:", err)
		writeError(w, http.StatusInternalServerError, "erreur interne")
		return
	}
	if !found {
		writeError(w, http.StatusNotFound, "commande introuvable")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
