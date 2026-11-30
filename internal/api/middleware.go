package api

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strings"

	"shop/internal/models"
	"shop/internal/store"
)

type ctxKey string

const userKey ctxKey = "user"

func bearerToken(r *http.Request) (string, bool) {
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	return token, ok && token != ""
}

func currentUser(r *http.Request) *models.User {
	u, _ := r.Context().Value(userKey).(*models.User)
	return u
}

func (s *Server) requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, ok := bearerToken(r)
		if !ok {
			writeError(w, http.StatusUnauthorized, "token manquant")
			return
		}

		user, err := store.GetUserBySession(s.db, token)
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusUnauthorized, "session invalide ou expirée")
			return
		}
		if err != nil {
			log.Println("auth:", err)
			writeError(w, http.StatusInternalServerError, "erreur interne")
			return
		}

		ctx := context.WithValue(r.Context(), userKey, user)
		next(w, r.WithContext(ctx))
	}
}

func (s *Server) requireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return s.requireAuth(func(w http.ResponseWriter, r *http.Request) {
		if currentUser(r).Role != "admin" {
			writeError(w, http.StatusForbidden, "réservé aux administrateurs")
			return
		}
		next(w, r)
	})
}
