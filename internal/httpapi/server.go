// Package httpapi expone la API HTTP.
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"casa"
	"casa/internal/store"
)

type Server struct {
	db       *pgxpool.Pool
	store    *store.Store
	devUser  string // solo desarrollo: actúa como este usuario si no hay sesión
	attempts *limiter
}

func New(db *pgxpool.Pool, st *store.Store, devUser string) *Server {
	return &Server{db: db, store: st, devUser: devUser, attempts: newLimiter()}
}

// Routes arma el router. Desde Go 1.22 el ServeMux estándar entiende
// métodos y parámetros ("GET /tasks/{id}"): no hace falta un framework.
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.health)

	mux.HandleFunc("POST /api/login", s.login)
	mux.HandleFunc("POST /api/logout", s.logout)
	mux.HandleFunc("GET /api/me", s.requireUser(s.me))
	mux.HandleFunc("PUT /api/me/password", s.requireUser(s.changePassword))
	mux.HandleFunc("GET /api/household", s.requireUser(s.getHousehold))
	mux.HandleFunc("PUT /api/household/scoreboard", s.requireUser(s.setShowScoreboard))
	mux.HandleFunc("GET /api/tasks", s.requireUser(s.listTasks))
	mux.HandleFunc("POST /api/tasks", s.requireUser(s.createTask))
	mux.HandleFunc("PUT /api/tasks/{id}", s.requireUser(s.updateTask))
	mux.HandleFunc("PUT /api/tasks/{id}/enabled", s.requireUser(s.setTaskEnabled))
	mux.HandleFunc("POST /api/tasks/{id}/complete", s.requireUser(s.completeTask))
	mux.HandleFunc("POST /api/tasks/{id}/claim", s.requireUser(s.claimTask))
	mux.HandleFunc("GET /api/penalties", s.requireUser(s.listPenalties))
	mux.HandleFunc("GET /api/scoreboard", s.requireUser(s.scoreboard))
	mux.HandleFunc("GET /api/history", s.requireUser(s.history))
	mux.HandleFunc("PUT /api/me/prize", s.requireUser(s.setPrize))
	mux.HandleFunc("DELETE /api/completions/{id}", s.requireUser(s.undoCompletion))

	mux.HandleFunc("GET /api/pantry", s.requireUser(s.getPantry))
	mux.HandleFunc("GET /api/shopping", s.requireUser(s.getShopping))
	mux.HandleFunc("POST /api/places", s.requireUser(s.createPlace))
	mux.HandleFunc("PUT /api/places/{id}", s.requireUser(s.updatePlace))
	mux.HandleFunc("PUT /api/places/{id}/enabled", s.requireUser(s.setPlaceEnabled))
	mux.HandleFunc("POST /api/places/{id}/spots", s.requireUser(s.createSpot))
	mux.HandleFunc("PUT /api/spots/{id}", s.requireUser(s.updateSpot))
	mux.HandleFunc("DELETE /api/spots/{id}", s.requireUser(s.deleteSpot))
	mux.HandleFunc("POST /api/products", s.requireUser(s.createProduct))
	mux.HandleFunc("PUT /api/products/{id}", s.requireUser(s.updateProduct))
	mux.HandleFunc("PUT /api/products/{id}/status", s.requireUser(s.setProductStatus))
	mux.HandleFunc("DELETE /api/products/{id}", s.requireUser(s.deleteProduct))
	return mux
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	dbOK := s.db.Ping(ctx) == nil
	status := http.StatusOK
	if !dbOK {
		status = http.StatusServiceUnavailable
	}
	writeJSON(w, status, map[string]any{"ok": dbOK, "version": casa.Version})
}

// ── Ayudantes de JSON y errores ───────────────────────────────────────

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// fail traduce errores del store a códigos HTTP.
func (s *Server) fail(w http.ResponseWriter, r *http.Request, err error) {
	var ve store.ValidationError
	switch {
	case errors.As(err, &ve): // errors.As: "¿este error es (o envuelve) un ValidationError?"
		writeError(w, http.StatusBadRequest, ve.Msg)
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "no encontrado")
	case errors.Is(err, store.ErrAlreadyDone), errors.Is(err, store.ErrAssigned),
		errors.Is(err, store.ErrClaimed):
		writeError(w, http.StatusConflict, err.Error())
	default:
		slog.Error("error interno", "err", err, "metodo", r.Method, "ruta", r.URL.Path)
		writeError(w, http.StatusInternalServerError, "algo salió mal")
	}
}

// decode lee el JSON del cuerpo. Rechaza campos desconocidos y cuerpos de más de 64 KB.
func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido: "+err.Error())
		return false
	}
	return true
}

func pathID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusBadRequest, "id inválido")
		return 0, false
	}
	return id, true
}
