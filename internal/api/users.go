package api

import (
	"errors"
	"log"
	"net/http"
	"net/mail"
	"strconv"
	"strings"

	"golang.org/x/crypto/bcrypt"

	"shop/internal/store"
)

type userRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"` 
	Role     string `json:"role"`
}


func readUser(w http.ResponseWriter, r *http.Request, passwordRequired bool) (req userRequest, hash string, ok bool) {
	if err := readJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "JSON invalide")
		return req, "", false
	}

	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	if _, err := mail.ParseAddress(req.Email); err != nil {
		writeError(w, http.StatusBadRequest, "email invalide")
		return req, "", false
	}
	if req.Role != "client" && req.Role != "admin" {
		writeError(w, http.StatusBadRequest, "le rôle doit être client ou admin")
		return req, "", false
	}
	if req.Password == "" && !passwordRequired {
		return req, "", true
	}
	if len(req.Password) < 8 {
		writeError(w, http.StatusBadRequest, "le mot de passe doit faire au moins 8 caractères")
		return req, "", false
	}

	h, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "erreur interne")
		return req, "", false
	}
	return req, string(h), true
}

func pathID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "id invalide")
		return 0, false
	}
	return id, true
}

func (s *Server) handleListUsers(w http.ResponseWriter, r *http.Request) {
	users, err := store.ListUsers(s.db)
	if err != nil {
		log.Println("list users:", err)
		writeError(w, http.StatusInternalServerError, "erreur interne")
		return
	}
	writeJSON(w, http.StatusOK, users)
}

func (s *Server) handleCreateUser(w http.ResponseWriter, r *http.Request) {
	req, hash, ok := readUser(w, r, true)
	if !ok {
		return
	}

	_, err := store.CreateUserWithRole(s.db, req.Email, hash, req.Role, true)
	if errors.Is(err, store.ErrEmailTaken) {
		writeError(w, http.StatusConflict, "cet email est déjà utilisé")
		return
	}
	if err != nil {
		log.Println("create user:", err)
		writeError(w, http.StatusInternalServerError, "erreur interne")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"message": "utilisateur créé"})
}

func (s *Server) handleUpdateUser(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	req, hash, ok := readUser(w, r, false)
	if !ok {
		return
	}
	if id == currentUser(r).ID && req.Role != "admin" {
		writeError(w, http.StatusBadRequest, "vous ne pouvez pas retirer votre propre rôle admin")
		return
	}

	found, err := store.UpdateUser(s.db, id, req.Email, req.Role, hash)
	if errors.Is(err, store.ErrEmailTaken) {
		writeError(w, http.StatusConflict, "cet email est déjà utilisé")
		return
	}
	if err != nil {
		log.Println("update user:", err)
		writeError(w, http.StatusInternalServerError, "erreur interne")
		return
	}
	if !found {
		writeError(w, http.StatusNotFound, "utilisateur introuvable")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "utilisateur modifié"})
}

func (s *Server) handleConfirmUser(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	found, err := store.ConfirmUserByID(s.db, id)
	if err != nil {
		log.Println("confirm user:", err)
		writeError(w, http.StatusInternalServerError, "erreur interne")
		return
	}
	if !found {
		writeError(w, http.StatusNotFound, "utilisateur introuvable")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "compte confirmé"})
}

func (s *Server) handleDeleteUser(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if id == currentUser(r).ID {
		writeError(w, http.StatusBadRequest, "vous ne pouvez pas supprimer votre propre compte")
		return
	}
	deleted, err := store.DeleteUser(s.db, id)
	if err != nil {
		log.Println("delete user:", err)
		writeError(w, http.StatusInternalServerError, "erreur interne")
		return
	}
	if !deleted {
		writeError(w, http.StatusConflict, "suppression impossible : utilisateur introuvable ou lié à des commandes")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "utilisateur supprimé"})
}