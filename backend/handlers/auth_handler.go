package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
	"localshare/models"
	"localshare/repository"
)

const sessionCookie = "localshare_session"

type AuthHandler struct{ users *repository.UserRepository }

func NewAuthHandler(users *repository.UserRepository) *AuthHandler { return &AuthHandler{users: users} }

func (h *AuthHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/auth/register", h.RegisterUser)
	mux.HandleFunc("POST /api/auth/login", h.Login)
	mux.HandleFunc("POST /api/auth/logout", h.Logout)
	mux.HandleFunc("GET /api/auth/me", h.Me)
}

func (h *AuthHandler) RegisterUser(w http.ResponseWriter, r *http.Request) {
	var input struct{ FirstName, LastName, Login, Password string }
	if !decodeJSON(w, r, &input) || strings.TrimSpace(input.FirstName) == "" || strings.TrimSpace(input.LastName) == "" || strings.TrimSpace(input.Login) == "" || len(input.Password) < 4 {
		sendError(w, http.StatusBadRequest, "заполните имя, фамилию, логин и пароль (минимум 4 символа)")
		return
	}
	login := strings.TrimSpace(input.Login)
	if login == "admin" {
		sendError(w, http.StatusConflict, "этот логин зарезервирован")
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		sendError(w, http.StatusInternalServerError, "не удалось защитить пароль")
		return
	}
	user := &models.SessionUser{
		User:         models.User{FirstName: strings.TrimSpace(input.FirstName), LastName: strings.TrimSpace(input.LastName), Login: login, Role: "user"},
		PasswordHash: string(hash),
	}
	if err := h.users.Create(user); err != nil {
		sendError(w, http.StatusConflict, "логин уже занят")
		return
	}
	sendJSON(w, http.StatusCreated, publicUser(user))
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var input struct{ Login, Password string }
	if !decodeJSON(w, r, &input) {
		return
	}
	user, err := h.users.ByLogin(strings.TrimSpace(input.Login))
	if err != nil || bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(input.Password)) != nil {
		sendError(w, http.StatusUnauthorized, "неверный логин или пароль")
		return
	}
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		sendError(w, 500, "не удалось создать сессию")
		return
	}
	token := hex.EncodeToString(tokenBytes)
	if err := h.users.CreateSession(token, user.ID, time.Now().Add(24*time.Hour)); err != nil {
		sendError(w, 500, "не удалось создать сессию")
		return
	}
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: token, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: 86400})
	sendJSON(w, http.StatusOK, publicUser(user))
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(sessionCookie); err == nil {
		_ = h.users.DeleteSession(c.Value)
	}
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: "", Path: "/", MaxAge: -1, HttpOnly: true})
	sendJSON(w, 200, map[string]string{"message": "вы вышли"})
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	user, err := currentUser(h.users, r)
	if err != nil {
		sendError(w, 401, "требуется вход")
		return
	}
	sendJSON(w, 200, publicUser(user))
}

func currentUser(users *repository.UserRepository, r *http.Request) (*models.SessionUser, error) {
	c, err := r.Cookie(sessionCookie)
	if err != nil {
		return nil, err
	}
	return users.UserBySession(c.Value)
}
func publicUser(user *models.SessionUser) models.User { return user.User }
func decodeJSON(w http.ResponseWriter, r *http.Request, value any) bool {
	if err := json.NewDecoder(r.Body).Decode(value); err != nil {
		sendError(w, 400, "некорректные данные")
		return false
	}
	return true
}
