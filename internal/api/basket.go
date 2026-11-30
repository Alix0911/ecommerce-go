package api

import (
	"errors"
	"log"
	"net/http"

	"shop/internal/models"
	"shop/internal/store"
)

const maxQuantity = 999

// openBasket récupère (ou crée) le panier ouvert de l'utilisateur connecté.
// En cas d'erreur, la réponse est déjà écrite et on renvoie nil.
func (s *Server) openBasket(w http.ResponseWriter, r *http.Request) *models.Basket {
	b, err := store.GetOrCreateOpenBasket(s.db, currentUser(r).ID)
	if err != nil {
		log.Println("open basket:", err)
		writeError(w, http.StatusInternalServerError, "erreur interne")
		return nil
	}
	return b
}

// findProduct retrouve un produit par sa ref. En cas d'erreur, la réponse est déjà écrite.
func (s *Server) findProduct(w http.ResponseWriter, ref string) *models.Product {
	p, err := store.GetProductByRef(s.db, ref)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "produit introuvable")
		return nil
	}
	if err != nil {
		log.Println("find product:", err)
		writeError(w, http.StatusInternalServerError, "erreur interne")
		return nil
	}
	return p
}

// respondBasket charge les lignes + le total TTC et renvoie le panier complet.
func (s *Server) respondBasket(w http.ResponseWriter, b *models.Basket) {
	if err := store.LoadBasketItems(s.db, b); err != nil {
		log.Println("load basket:", err)
		writeError(w, http.StatusInternalServerError, "erreur interne")
		return
	}
	writeJSON(w, http.StatusOK, b)
}

func (s *Server) handleGetBasket(w http.ResponseWriter, r *http.Request) {
	b := s.openBasket(w, r)
	if b == nil {
		return
	}
	s.respondBasket(w, b)
}

type addItemRequest struct {
	ProductRef string `json:"product_ref"`
	Quantity   int64  `json:"quantity"`
}

func (s *Server) handleAddBasketItem(w http.ResponseWriter, r *http.Request) {
	var req addItemRequest
	if err := readJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "JSON invalide")
		return
	}
	if req.Quantity <= 0 || req.Quantity > maxQuantity {
		writeError(w, http.StatusBadRequest, "la quantité doit être comprise entre 1 et 999")
		return
	}

	p := s.findProduct(w, req.ProductRef)
	if p == nil {
		return
	}
	b := s.openBasket(w, r)
	if b == nil {
		return
	}

	ok, err := store.AddItem(s.db, b.ID, p.ID, req.Quantity, maxQuantity)
	if err != nil {
		log.Println("add item:", err)
		writeError(w, http.StatusInternalServerError, "erreur interne")
		return
	}
	if !ok {
		writeError(w, http.StatusBadRequest, "quantité maximale (999) dépassée pour ce produit")
		return
	}
	s.respondBasket(w, b)
}

type updateItemRequest struct {
	Quantity int64 `json:"quantity"`
}

func (s *Server) handleUpdateBasketItem(w http.ResponseWriter, r *http.Request) {
	var req updateItemRequest
	if err := readJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "JSON invalide")
		return
	}
	if req.Quantity < 0 || req.Quantity > maxQuantity {
		writeError(w, http.StatusBadRequest, "la quantité doit être comprise entre 0 et 999")
		return
	}

	p := s.findProduct(w, r.PathValue("ref"))
	if p == nil {
		return
	}
	b := s.openBasket(w, r)
	if b == nil {
		return
	}

	// quantité 0 = suppression de la ligne
	var found bool
	var err error
	if req.Quantity == 0 {
		found, err = store.RemoveItem(s.db, b.ID, p.ID)
	} else {
		found, err = store.SetItemQuantity(s.db, b.ID, p.ID, req.Quantity)
	}
	if err != nil {
		log.Println("update item:", err)
		writeError(w, http.StatusInternalServerError, "erreur interne")
		return
	}
	if !found {
		writeError(w, http.StatusNotFound, "ce produit n'est pas dans le panier")
		return
	}
	s.respondBasket(w, b)
}

func (s *Server) handleRemoveBasketItem(w http.ResponseWriter, r *http.Request) {
	p := s.findProduct(w, r.PathValue("ref"))
	if p == nil {
		return
	}
	b := s.openBasket(w, r)
	if b == nil {
		return
	}

	found, err := store.RemoveItem(s.db, b.ID, p.ID)
	if err != nil {
		log.Println("remove item:", err)
		writeError(w, http.StatusInternalServerError, "erreur interne")
		return
	}
	if !found {
		writeError(w, http.StatusNotFound, "ce produit n'est pas dans le panier")
		return
	}
	s.respondBasket(w, b)
}

func (s *Server) handleClearBasket(w http.ResponseWriter, r *http.Request) {
	b := s.openBasket(w, r)
	if b == nil {
		return
	}
	if err := store.ClearBasket(s.db, b.ID); err != nil {
		log.Println("clear basket:", err)
		writeError(w, http.StatusInternalServerError, "erreur interne")
		return
	}
	s.respondBasket(w, b)
}
