package api

import (
	"crypto/rand"
	"errors"
	"log"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"shop/internal/ids"
	"shop/internal/store"
)

type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	var req credentials
	if err := readJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "JSON invalide")
		return
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))
	if _, err := mail.ParseAddress(email); err != nil {
		writeError(w, http.StatusBadRequest, "email invalide")
		return
	}
	if len(req.Password) < 8 {
		writeError(w, http.StatusBadRequest, "le mot de passe doit faire au moins 8 caractères")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "erreur interne")
		return
	}

	code, err := ids.Code()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "erreur interne")
		return
	}

	_, err = store.CreateUser(s.db, email, string(hash), code)
	if errors.Is(err, store.ErrEmailTaken) {
		writeError(w, http.StatusConflict, "cet email est déjà utilisé")
		return
	}
	if err != nil {
		log.Println("register:", err)
		writeError(w, http.StatusInternalServerError, "erreur interne")
		return
	}

	log.Printf("[EMAIL] code de confirmation pour %s : %s", email, code)

	writeJSON(w, http.StatusCreated, map[string]string{
		"message": "compte créé, entrez le code de confirmation reçu par email",
	})
}

type confirmRequest struct {
	Email string `json:"email"`
	Code  string `json:"code"`
}

func (s *Server) handleConfirm(w http.ResponseWriter, r *http.Request) {
	var req confirmRequest
	if err := readJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "JSON invalide")
		return
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))

	ok, err := store.ConfirmUser(s.db, email, strings.TrimSpace(req.Code))
	if err != nil {
		log.Println("confirm:", err)
		writeError(w, http.StatusInternalServerError, "erreur interne")
		return
	}
	if !ok {
		writeError(w, http.StatusBadRequest, "code invalide ou compte déjà confirmé")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "compte confirmé"})
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req credentials
	if err := readJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "JSON invalide")
		return
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))

	user, err := store.GetUserByEmail(s.db, email)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusUnauthorized, "email ou mot de passe incorrect")
		return
	}
	if err != nil {
		log.Println("login:", err)
		writeError(w, http.StatusInternalServerError, "erreur interne")
		return
	}

	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)) != nil {
		writeError(w, http.StatusUnauthorized, "email ou mot de passe incorrect")
		return
	}

	if !user.Confirmed {
		writeError(w, http.StatusForbidden, "compte non confirmé")
		return
	}

	token := rand.Text()
	if err := store.CreateSession(s.db, user.ID, token, 24*time.Hour); err != nil {
		log.Println("login session:", err)
		writeError(w, http.StatusInternalServerError, "erreur interne")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"token": token,
		"user":  user,
	})
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, currentUser(r))
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	token, _ := bearerToken(r)
	if err := store.DeleteSession(s.db, token); err != nil {
		log.Println("logout:", err)
		writeError(w, http.StatusInternalServerError, "erreur interne")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "déconnecté"})
}

type forgotRequest struct {
	Email string `json:"email"`
}

func (s *Server) handleForgotPassword(w http.ResponseWriter, r *http.Request) {
	var req forgotRequest
	if err := readJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "JSON invalide")
		return
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))

	code, err := ids.Code()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "erreur interne")
		return
	}
	if err := store.SetResetCode(s.db, email, code); err != nil {
		log.Println("forgot:", err)
		writeError(w, http.StatusInternalServerError, "erreur interne")
		return
	}

	log.Printf("[EMAIL] code de réinitialisation pour %s : %s", email, code)

	writeJSON(w, http.StatusOK, map[string]string{
		"message": "si ce compte existe, un code de réinitialisation a été envoyé",
	})
}

type resetRequest struct {
	Email       string `json:"email"`
	Code        string `json:"code"`
	NewPassword string `json:"new_password"`
}

func (s *Server) handleResetPassword(w http.ResponseWriter, r *http.Request) {
	var req resetRequest
	if err := readJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "JSON invalide")
		return
	}
	if len(req.NewPassword) < 8 {
		writeError(w, http.StatusBadRequest, "le mot de passe doit faire au moins 8 caractères")
		return
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))

	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "erreur interne")
		return
	}

	ok, err := store.ResetPassword(s.db, email, strings.TrimSpace(req.Code), string(hash))
	if err != nil {
		log.Println("reset:", err)
		writeError(w, http.StatusInternalServerError, "erreur interne")
		return
	}
	if !ok {
		writeError(w, http.StatusBadRequest, "code invalide")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "mot de passe modifié, reconnectez-vous"})
}
