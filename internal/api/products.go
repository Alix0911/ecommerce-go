package api

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"shop/internal/store"
)

type createProductRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Category    string `json:"category"`
	PriceHT     int64  `json:"price_ht"`
	VATRate     *int64 `json:"vat_rate"`
}

func (s *Server) handleCreateProduct(w http.ResponseWriter, r *http.Request) {
	var req createProductRequest
	if err := readJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "JSON invalide")
		return
	}

	name := strings.TrimSpace(req.Name)
	category := strings.TrimSpace(req.Category)
	if name == "" || category == "" {
		writeError(w, http.StatusBadRequest, "le nom et la catégorie sont obligatoires")
		return
	}
	if req.PriceHT < 0 {
		writeError(w, http.StatusBadRequest, "le prix doit être positif")
		return
	}
	vat := int64(20)
	if req.VATRate != nil {
		vat = *req.VATRate
	}
	if vat < 0 || vat > 100 {
		writeError(w, http.StatusBadRequest, "taux de TVA invalide")
		return
	}

	p, err := store.CreateProduct(s.db, name, strings.TrimSpace(req.Description), category, req.PriceHT, vat)
	if err != nil {
		log.Println("create product:", err)
		writeError(w, http.StatusInternalServerError, "erreur interne")
		return
	}
	writeJSON(w, http.StatusCreated, p)
}

func optInt(r *http.Request, name string) (*int64, error) {
	v := r.URL.Query().Get(name)
	if v == "" {
		return nil, nil
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return nil, err
	}
	return &n, nil
}

func (s *Server) handleSearchProducts(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := store.ProductFilter{
		Query:    strings.TrimSpace(q.Get("q")),
		Category: strings.TrimSpace(q.Get("category")),
	}

	var err error
	params := []struct {
		name string
		dest **int64
	}{
		{"min_ht", &f.MinHT}, {"max_ht", &f.MaxHT},
		{"min_ttc", &f.MinTTC}, {"max_ttc", &f.MaxTTC},
	}
	for _, p := range params {
		if *p.dest, err = optInt(r, p.name); err != nil {
			writeError(w, http.StatusBadRequest, p.name+" doit être un entier (en centimes)")
			return
		}
	}

	products, err := store.SearchProducts(s.db, f)
	if err != nil {
		log.Println("search products:", err)
		writeError(w, http.StatusInternalServerError, "erreur interne")
		return
	}
	writeJSON(w, http.StatusOK, products)
}

func (s *Server) handleGetProduct(w http.ResponseWriter, r *http.Request) {
	p, err := store.GetProductByRef(s.db, r.PathValue("ref"))
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "produit introuvable")
		return
	}
	if err != nil {
		log.Println("get product:", err)
		writeError(w, http.StatusInternalServerError, "erreur interne")
		return
	}
	writeJSON(w, http.StatusOK, p)
}
