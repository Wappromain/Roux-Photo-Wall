package api

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/Wappromain/roux-photo-wall/internal/photos"
)

// ThemeConfig says which theme is current and what to fall back to.
type ThemeConfig struct {
	Key   string // stored theme value, e.g. "christmas"
	Label string // shown on screen, e.g. "Christmas"
}

type Server struct {
	store  photos.Store
	theme  ThemeConfig
	logger *slog.Logger
	mux    *http.ServeMux
}

func NewServer(store photos.Store, theme ThemeConfig, logger *slog.Logger) *Server {
	s := &Server{store: store, theme: theme, logger: logger, mux: http.NewServeMux()}
	s.mux.HandleFunc("GET /healthz", s.handleHealth)
	s.mux.HandleFunc("GET /api/slideshow", s.handleSlideshow)
	s.mux.HandleFunc("GET /api/photos", s.handleList)
	s.mux.HandleFunc("GET /api/photos/{id}", s.handleGet)
	s.mux.HandleFunc("POST /api/photos", s.handleCreate)
	s.mux.HandleFunc("PUT /api/photos/{id}", s.handleUpdate)
	s.mux.HandleFunc("DELETE /api/photos/{id}", s.handleDelete)
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleSlideshow(w http.ResponseWriter, r *http.Request) {
	all, err := s.store.List(r.Context(), "")
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	var themed, others []photos.Photo
	for _, p := range all {
		if strings.EqualFold(p.Theme, s.theme.Key) {
			themed = append(themed, p)
		} else {
			others = append(others, p)
		}
	}
	writeJSON(w, http.StatusOK, photos.BuildSlideshow(s.theme.Label, themed, others))
}

func (s *Server) handleList(w http.ResponseWriter, r *http.Request) {
	list, err := s.store.List(r.Context(), r.URL.Query().Get("theme"))
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) handleGet(w http.ResponseWriter, r *http.Request) {
	p, err := s.store.Get(r.Context(), r.PathValue("id"))
	switch {
	case errors.Is(err, photos.ErrNotFound):
		writeError(w, http.StatusNotFound, "photo not found")
	case err != nil:
		s.serverError(w, r, err)
	default:
		writeJSON(w, http.StatusOK, p)
	}
}

func (s *Server) handleCreate(w http.ResponseWriter, r *http.Request) {
	var p photos.Photo
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if msg := validate(p); msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}
	err := s.store.Create(r.Context(), p)
	switch {
	case errors.Is(err, photos.ErrAlreadyExists):
		writeError(w, http.StatusConflict, "photo already exists")
	case err != nil:
		s.serverError(w, r, err)
	default:
		writeJSON(w, http.StatusCreated, p)
	}
}

func (s *Server) handleUpdate(w http.ResponseWriter, r *http.Request) {
	var p photos.Photo
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	p.ID = r.PathValue("id") // the URL decides which photo is updated
	if msg := validate(p); msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}
	err := s.store.Update(r.Context(), p)
	switch {
	case errors.Is(err, photos.ErrNotFound):
		writeError(w, http.StatusNotFound, "photo not found")
	case err != nil:
		s.serverError(w, r, err)
	default:
		writeJSON(w, http.StatusOK, p)
	}
}

func (s *Server) handleDelete(w http.ResponseWriter, r *http.Request) {
	err := s.store.Delete(r.Context(), r.PathValue("id"))
	switch {
	case errors.Is(err, photos.ErrNotFound):
		writeError(w, http.StatusNotFound, "photo not found")
	case err != nil:
		s.serverError(w, r, err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

func validate(p photos.Photo) string {
	switch {
	case p.ID == "":
		return "id is required"
	case p.Theme == "":
		return "theme is required"
	case p.ImageKey == "":
		return "imageKey is required"
	}
	return ""
}

// serverError logs the real cause but shows the client a generic message.
func (s *Server) serverError(w http.ResponseWriter, r *http.Request, err error) {
	s.logger.Error("request failed", "method", r.Method, "path", r.URL.Path, "error", err)
	writeError(w, http.StatusInternalServerError, "internal server error")
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
