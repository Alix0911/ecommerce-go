package api

import (
	"database/sql"
	"net/http"
)

type Server struct {
	db *sql.DB
}

func New(db *sql.DB) *Server {
	return &Server{db: db}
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

	mux.HandleFunc("POST /api/admin/products", s.requireAdmin(s.handleCreateProduct))
	mux.HandleFunc("GET /api/admin/users", s.requireAdmin(s.handleListUsers))
	mux.HandleFunc("POST /api/admin/users", s.requireAdmin(s.handleCreateUser))
	mux.HandleFunc("PUT /api/admin/users/{id}", s.requireAdmin(s.handleUpdateUser))
	mux.HandleFunc("POST /api/admin/users/{id}/confirm", s.requireAdmin(s.handleConfirmUser))
	mux.HandleFunc("DELETE /api/admin/users/{id}", s.requireAdmin(s.handleDeleteUser))

	return mux
}
