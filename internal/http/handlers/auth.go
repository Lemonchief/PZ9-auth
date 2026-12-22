package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"example.com/pz9-auth/internal/core"
	"example.com/pz9-auth/internal/repo"
	"golang.org/x/crypto/bcrypt"
	"net/http"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"
)

type AuthHandler struct {
	Users      *repo.UserRepo
	BcryptCost int
}
type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var in credentials
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		writeErr(w, 400, "invalid_json")
		return
	}
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	address, e := mail.ParseAddress(in.Email)
	if e != nil || address.Address != in.Email || utf8.RuneCountInString(in.Password) < 8 || len(in.Password) > 72 {
		writeErr(w, 400, "invalid_email_or_password_length")
		return
	}
	hash, e := bcrypt.GenerateFromPassword([]byte(in.Password), h.BcryptCost)
	if e != nil {
		writeErr(w, 500, "hash_failed")
		return
	}
	u := core.User{Email: in.Email, PasswordHash: string(hash)}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	if e = h.Users.Create(ctx, &u); e != nil {
		if errors.Is(e, repo.ErrEmailTaken) {
			writeErr(w, 409, "email_taken")
		} else {
			writeErr(w, 500, "db_error")
		}
		return
	}
	writeJSON(w, 201, map[string]any{"status": "ok", "user": map[string]any{"id": u.ID, "email": u.Email}})
}
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var in credentials
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		writeErr(w, 400, "invalid_json")
		return
	}
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	if in.Email == "" || in.Password == "" {
		writeErr(w, 400, "email_and_password_required")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	u, e := h.Users.ByEmail(ctx, in.Email)
	if errors.Is(e, repo.ErrUserNotFound) {
		writeErr(w, 401, "invalid_credentials")
		return
	}
	if e != nil {
		writeErr(w, 500, "db_error")
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(in.Password)) != nil {
		writeErr(w, 401, "invalid_credentials")
		return
	}
	writeJSON(w, 200, map[string]any{"status": "ok", "user": map[string]any{"id": u.ID, "email": u.Email}})
}
func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
func writeErr(w http.ResponseWriter, code int, message string) {
	writeJSON(w, code, map[string]string{"error": message})
}
