package handlers

import (
	"net/http"
	"strconv"

	"localshare/repository"
)

type AdminHandler struct{ users *repository.UserRepository }

func NewAdminHandler(users *repository.UserRepository) *AdminHandler {
	return &AdminHandler{users: users}
}

func (h *AdminHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/admin/users", h.Users)
	mux.HandleFunc("GET /api/admin/users/{id}", h.User)
}

func (h *AdminHandler) Users(w http.ResponseWriter, r *http.Request) {
	user, err := currentUser(h.users, r)
	if err != nil || user.Role != "admin" {
		sendError(w, http.StatusForbidden, "только для администратора")
		return
	}
	users, err := h.users.List()
	if err != nil {
		sendError(w, 500, "не удалось получить пользователей")
		return
	}
	sendJSON(w, 200, users)
}

func (h *AdminHandler) User(w http.ResponseWriter, r *http.Request) {
	current, err := currentUser(h.users, r)
	if err != nil || current.Role != "admin" {
		sendError(w, http.StatusForbidden, "только для администратора")
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		sendError(w, 400, "неверный id")
		return
	}
	user, err := h.users.ByID(id)
	if err != nil {
		sendError(w, 404, "пользователь не найден")
		return
	}
	sendJSON(w, 200, publicUser(user))
}
