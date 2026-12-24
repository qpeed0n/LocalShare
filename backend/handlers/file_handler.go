package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"localshare/config"
	"localshare/repository"
	"localshare/services"
)

type FileHandler struct {
	service *services.FileService
	users   *repository.UserRepository
}

func NewFileHandler(service *services.FileService, users *repository.UserRepository) *FileHandler {
	return &FileHandler{service: service, users: users}
}

func (h *FileHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/files/upload", h.Upload)
	mux.HandleFunc("GET /api/files", h.List)
	mux.HandleFunc("GET /api/files/{id}", h.Get)
	mux.HandleFunc("GET /api/files/{id}/download", h.Download)
	mux.HandleFunc("DELETE /api/files/{id}", h.Delete)
}

func (h *FileHandler) Upload(w http.ResponseWriter, r *http.Request) {
	user, err := currentUser(h.users, r)
	if err != nil {
		sendError(w, http.StatusUnauthorized, "требуется вход")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, config.MaxRequestSize)
	defer func() {
		if r.MultipartForm != nil {
			if err := r.MultipartForm.RemoveAll(); err != nil {
				log.Println("ошибка очистки временных файлов загрузки:", err)
			}
		}
	}()

	file, header, err := r.FormFile("file")
	if err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			sendError(w, http.StatusRequestEntityTooLarge, "размер запроса превышает допустимый лимит")
			return
		}
		sendError(w, 400, "файл не получен (слишком большой или нет поля \"file\")")
		return
	}
	defer file.Close()
	if header.Size > config.MaxUploadSize {
		sendError(w, http.StatusRequestEntityTooLarge, "размер файла превышает 500 МиБ")
		return
	}

	saved, err := h.service.Upload(file, header, user.ID)
	if err != nil {
		if errors.Is(err, services.ErrFileTooLarge) {
			sendError(w, http.StatusRequestEntityTooLarge, "размер файла превышает 500 МиБ")
			return
		}
		if errors.Is(err, services.ErrInvalidFilename) {
			sendError(w, http.StatusBadRequest, "неверное имя файла")
			return
		}
		log.Println("ошибка загрузки:", err)
		sendError(w, 500, "не удалось сохранить файл")
		return
	}
	sendJSON(w, 201, saved)
}

func (h *FileHandler) List(w http.ResponseWriter, r *http.Request) {
	user, err := currentUser(h.users, r)
	if err != nil {
		sendError(w, http.StatusUnauthorized, "требуется вход")
		return
	}
	since := time.Now().Add(-30 * 24 * time.Hour)
	if period := r.URL.Query().Get("period"); period == "hour" {
		since = time.Now().Add(-time.Hour)
	} else if period == "day" {
		since = time.Now().Add(-24 * time.Hour)
	}
	files, err := h.service.GetAll(user.ID, since, user.Role == "admin")
	if err != nil {
		log.Println("ошибка списка:", err)
		sendError(w, 500, "не удалось получить список файлов")
		return
	}
	sendJSON(w, 200, files)
}

func (h *FileHandler) Get(w http.ResponseWriter, r *http.Request) {
	user, authErr := currentUser(h.users, r)
	if authErr != nil {
		sendError(w, http.StatusUnauthorized, "требуется вход")
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		sendError(w, 400, "неверный id")
		return
	}
	f, err := h.service.GetByID(id)
	if err == sql.ErrNoRows {
		sendError(w, 404, "файл не найден")
		return
	}
	if err != nil {
		log.Println("ошибка:", err)
		sendError(w, 500, "ошибка сервера")
		return
	}
	if user.Role != "admin" && f.UserID != user.ID {
		sendError(w, http.StatusForbidden, "нет доступа")
		return
	}
	sendJSON(w, 200, f)
}

func (h *FileHandler) Download(w http.ResponseWriter, r *http.Request) {
	user, authErr := currentUser(h.users, r)
	if authErr != nil {
		sendError(w, http.StatusUnauthorized, "требуется вход")
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		sendError(w, 400, "неверный id")
		return
	}
	f, err := h.service.GetByID(id)
	if err == sql.ErrNoRows {
		sendError(w, 404, "файл не найден")
		return
	}
	if err != nil {
		log.Println("ошибка:", err)
		sendError(w, 500, "ошибка сервера")
		return
	}
	if user.Role != "admin" && f.UserID != user.ID {
		sendError(w, http.StatusForbidden, "нет доступа")
		return
	}

	w.Header().Set("Content-Disposition", "attachment; filename*=UTF-8''"+url.PathEscape(f.Name))
	http.ServeFile(w, r, h.service.PathOf(f.StoredName))
}

func (h *FileHandler) Delete(w http.ResponseWriter, r *http.Request) {
	user, authErr := currentUser(h.users, r)
	if authErr != nil {
		sendError(w, http.StatusUnauthorized, "требуется вход")
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		sendError(w, 400, "неверный id")
		return
	}
	f, getErr := h.service.GetByID(id)
	if getErr == sql.ErrNoRows {
		sendError(w, 404, "файл не найден")
		return
	}
	if getErr != nil {
		sendError(w, 500, "ошибка сервера")
		return
	}
	if user.Role != "admin" && f.UserID != user.ID {
		sendError(w, http.StatusForbidden, "нет доступа")
		return
	}
	if err := h.service.Delete(id); err != nil {
		log.Println("ошибка удаления:", err)
		sendError(w, http.StatusInternalServerError, "не удалось удалить файл")
		return
	}
	sendJSON(w, 200, map[string]string{"message": "файл удалён"})
}

func sendJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func sendError(w http.ResponseWriter, status int, message string) {
	sendJSON(w, status, map[string]string{"error": message})
}
