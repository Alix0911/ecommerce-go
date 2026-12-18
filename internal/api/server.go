package api

import (
	"database/sql"
	"net/http"

	"shop/internal/payment"
)

type Server struct {
	db     *sql.DB
	stripe *payment.Stripe // nil si STRIPE_SECRET_KEY n'est pas définie : le paiement est alors refusé
}

func New(db *sql.DB, stripe *payment.Stripe) *Server {
	return &Server{db: db, stripe: stripe}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/register", s.handleRegister)
	mux.HandleFunc("POST /api/confirm", s.handleConfirm)
	mux.HandleFunc("POST /api/login", s.handleLogin)
	mux.HandleFunc("POST /api/password/forgot", s.handleForgotPassword)
	mux.HandleFunc("POST /api/password/reset", s.handleResetPassword)

	mux.HandleFunc("GET /api/me", s.requireAuth(s.handleMe))
	mux.HandleFunc("POST /api/logout", s.requireAuth(s.handleLogout))

	mux.HandleFunc("GET /api/products", s.handleSearchProducts)
	mux.HandleFunc("GET /api/products/{ref}", s.handleGetProduct)

	mux.HandleFunc("GET /api/basket", s.requireAuth(s.handleGetBasket))
	mux.HandleFunc("DELETE /api/basket", s.requireAuth(s.handleClearBasket))
	mux.HandleFunc("POST /api/basket/items", s.requireAuth(s.handleAddBasketItem))
	mux.HandleFunc("PUT /api/basket/items/{ref}", s.requireAuth(s.handleUpdateBasketItem))
	mux.HandleFunc("DELETE /api/basket/items/{ref}", s.requireAuth(s.handleRemoveBasketItem))
	mux.HandleFunc("POST /api/basket/pay", s.requireAuth(s.handlePayBasket))

	mux.HandleFunc("GET /api/orders", s.requireAuth(s.handleMyOrders))

	mux.HandleFunc("POST /api/admin/products", s.requireAdmin(s.handleCreateProduct))
	mux.HandleFunc("GET /api/admin/users", s.requireAdmin(s.handleListUsers))
	mux.HandleFunc("POST /api/admin/users", s.requireAdmin(s.handleCreateUser))
	mux.HandleFunc("PUT /api/admin/users/{id}", s.requireAdmin(s.handleUpdateUser))
	mux.HandleFunc("POST /api/admin/users/{id}/confirm", s.requireAdmin(s.handleConfirmUser))
	mux.HandleFunc("DELETE /api/admin/users/{id}", s.requireAdmin(s.handleDeleteUser))

	mux.HandleFunc("GET /api/admin/orders", s.requireAdmin(s.handleListOrders))
	mux.HandleFunc("POST /api/admin/orders", s.requireAdmin(s.handleCreateOrder))
	mux.HandleFunc("PUT /api/admin/orders/{ref}/status", s.requireAdmin(s.handleUpdateOrderStatus))
	mux.HandleFunc("DELETE /api/admin/orders/{ref}", s.requireAdmin(s.handleDeleteOrder))

	return mux
}
