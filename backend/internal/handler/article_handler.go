package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"test-sharing-vision-backend/internal/model"
	"test-sharing-vision-backend/internal/repository"
)

type ArticleHandler struct {
	repo *repository.ArticleRepository
}

func NewArticleHandler(repo *repository.ArticleRepository) *ArticleHandler {
	return &ArticleHandler{repo: repo}
}

func (h *ArticleHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /health", h.Health)
	mux.HandleFunc("POST /article/", h.Create)
	mux.HandleFunc("POST /article", h.Create)
	mux.HandleFunc("GET /article/{limit}/{offset}", h.List)
	mux.HandleFunc("GET /article/{id}", h.GetByID)
	mux.HandleFunc("PUT /article/{id}", h.Update)
	mux.HandleFunc("PATCH /article/{id}", h.Update)
	mux.HandleFunc("POST /article/{id}", h.Update)
	mux.HandleFunc("DELETE /article/{id}", h.Delete)
}

func (h *ArticleHandler) Health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *ArticleHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req model.ArticleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Format JSON tidak valid"})
		return
	}

	if errs := req.Validate(); len(errs) > 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error":   "Validasi gagal",
			"details": errs,
		})
		return
	}

	if _, err := h.repo.Create(r.Context(), req); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal membuat artikel"})
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{})
}

func (h *ArticleHandler) List(w http.ResponseWriter, r *http.Request) {
	limit, err := strconv.Atoi(r.PathValue("limit"))
	if err != nil || limit < 1 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Parameter limit harus berupa angka positif"})
		return
	}
	if limit > 1000 {
		limit = 1000
	}

	offset, err := strconv.Atoi(r.PathValue("offset"))
	if err != nil || offset < 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Parameter offset harus berupa angka 0 atau lebih"})
		return
	}

	status := strings.TrimSpace(r.URL.Query().Get("status"))
	articles, err := h.repo.List(r.Context(), limit, offset, status)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal mengambil daftar artikel"})
		return
	}

	writeJSON(w, http.StatusOK, articles)
}

func (h *ArticleHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ID artikel tidak valid"})
		return
	}

	article, err := h.repo.GetByID(r.Context(), id)
	if errors.Is(err, repository.ErrNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Artikel tidak ditemukan"})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal mengambil detail artikel"})
		return
	}

	writeJSON(w, http.StatusOK, article)
}

func (h *ArticleHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ID artikel tidak valid"})
		return
	}

	var req model.ArticleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Format JSON tidak valid"})
		return
	}

	if errs := req.Validate(); len(errs) > 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error":   "Validasi gagal",
			"details": errs,
		})
		return
	}

	err = h.repo.Update(r.Context(), id, req)
	if errors.Is(err, repository.ErrNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Artikel tidak ditemukan"})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal mengubah artikel"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{})
}

func (h *ArticleHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ID artikel tidak valid"})
		return
	}

	err = h.repo.Delete(r.Context(), id)
	if errors.Is(err, repository.ErrNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Artikel tidak ditemukan"})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal menghapus artikel"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{})
}

func parseID(r *http.Request) (int, error) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		return 0, errors.New("invalid id")
	}
	return id, nil
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
