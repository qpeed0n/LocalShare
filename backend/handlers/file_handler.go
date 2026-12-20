package handlers

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"net/url"
	"strconv"

	"localshare/config"
	"localshare/services"
)

type FileHandler struct {
	service *services.FileService
}

func NewFileHandler(service *services.FileService) *FileHandler {
	return &FileHandler{service: service}
}

func (h *FileHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/files/upload", h.Upload)
	mux.HandleFunc("GET /api/files", h.List)
	mux.HandleFunc("GET /api/files/{id}", h.Get)
	mux.HandleFunc("GET /api/files/{id}/download", h.Download)
	mux.HandleFunc("DELETE /api/files/{id}", h.Delete)
}

func (h *FileHandler) Upload(w http.ResponseWriter, r *http.Request) {

	r.Body = http.MaxBytesReader(w, r.Body, config.MaxUploadSize)

	file, header, err := r.FormFile("file")
	if err != nil {
		sendError(w, 400, "файл не получен (слишком большой или нет поля \"file\")")
		return
	}
	defer file.Close()

	saved, err := h.service.Upload(file, header)
	if err != nil {
		log.Println("ошибка загрузки:", err)
		sendError(w, 500, "не удалось сохранить файл")
		return
	}
	sendJSON(w, 201, saved)
}

func (h *FileHandler) List(w http.ResponseWriter, r *http.Request) {
	files, err := h.service.GetAll()
	if err != nil {
		log.Println("ошибка списка:", err)
		sendError(w, 500, "не удалось получить список файлов")
		return
	}
	sendJSON(w, 200, files)
}

func (h *FileHandler) Get(w http.ResponseWriter, r *http.Request) {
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
	sendJSON(w, 200, f)
}

func (h *FileHandler) Download(w http.ResponseWriter, r *http.Request) {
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

	w.Header().Set("Content-Disposition", "attachment; filename*=UTF-8''"+url.PathEscape(f.Name))
	http.ServeFile(w, r, h.service.PathOf(f.StoredName))
}

func (h *FileHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		sendError(w, 400, "неверный id")
		return
	}
	err = h.service.Delete(id)
	if err == sql.ErrNoRows {
		sendError(w, 404, "файл не найден")
		return
	}
	if err != nil {
		log.Println("ошибка удаления:", err)
		sendError(w, 500, "не удалось удалить файл")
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