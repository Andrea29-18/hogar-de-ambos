package httpapi

import (
	"net/http"
	"time"

	"casa/internal/store"
)

// GET /api/tasks            → tareas activas con su estado de hoy, ya ordenadas.
// GET /api/tasks?disabled=1 → tareas deshabilitadas (para reactivarlas).
func (s *Server) listTasks(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r.Context())
	if err := s.store.ApplyPenalties(r.Context(), u.HouseholdID); err != nil {
		s.fail(w, r, err)
		return
	}
	disabled := r.URL.Query().Get("disabled") == "1"
	ts, err := s.store.ListTasks(r.Context(), u.HouseholdID, disabled)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, ts)
}

// POST /api/tasks
func (s *Server) createTask(w http.ResponseWriter, r *http.Request) {
	var in store.TaskInput
	if !decode(w, r, &in) {
		return
	}
	t, err := s.store.CreateTask(r.Context(), userFrom(r.Context()).HouseholdID, in)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, t)
}

// PUT /api/tasks/{id} — reemplaza la tarea completa.
func (s *Server) updateTask(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var in store.TaskInput
	if !decode(w, r, &in) {
		return
	}
	t, err := s.store.UpdateTask(r.Context(), userFrom(r.Context()).HouseholdID, id, in)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, t)
}

// enabledInput es el cuerpo de PUT .../enabled. Puntero para distinguir
// "no vino" (nil) de "vino false".
type enabledInput struct {
	Enabled *bool `json:"enabled"`
}

func decodeEnabled(w http.ResponseWriter, r *http.Request) (bool, bool) {
	var in enabledInput
	if !decode(w, r, &in) {
		return false, false
	}
	if in.Enabled == nil {
		writeError(w, http.StatusBadRequest, `falta "enabled": true o false`)
		return false, false
	}
	return *in.Enabled, true
}

// PUT /api/tasks/{id}/enabled  {"enabled": false} → deshabilitar (nunca se borra)
func (s *Server) setTaskEnabled(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	enabled, ok := decodeEnabled(w, r)
	if !ok {
		return
	}
	t, err := s.store.SetTaskEnabled(r.Context(), userFrom(r.Context()).HouseholdID, id, enabled)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, t)
}

// POST /api/tasks/{id}/complete → {completion_id, task}
func (s *Server) completeTask(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	u := userFrom(r.Context())
	cid, err := s.store.Complete(r.Context(), u.HouseholdID, id, u.ID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	t, err := s.store.GetTask(r.Context(), u.HouseholdID, id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"completion_id": cid, "task": t})
}

// GET /api/penalties?month=2026-12 → penalizaciones del mes (por defecto, el actual).
func (s *Server) listPenalties(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r.Context())
	var month time.Time // vacío = el mes actual en la zona de la casa
	if m := r.URL.Query().Get("month"); m != "" {
		var err error
		if month, err = time.Parse("2006-01", m); err != nil {
			writeError(w, http.StatusBadRequest, "month debe ser AAAA-MM")
			return
		}
	}
	if err := s.store.ApplyPenalties(r.Context(), u.HouseholdID); err != nil {
		s.fail(w, r, err)
		return
	}
	ps, err := s.store.Penalties(r.Context(), u.HouseholdID, month)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, ps)
}

// POST /api/tasks/{id}/claim → "yo me encargo". No hay forma de soltarla:
// dura hasta que alguien la hace.
func (s *Server) claimTask(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	u := userFrom(r.Context())
	t, err := s.store.Claim(r.Context(), u.HouseholdID, id, u.ID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, t)
}

// DELETE /api/completions/{id} → deshace un "Hecho" propio de las últimas 24 h.
func (s *Server) undoCompletion(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	u := userFrom(r.Context())
	taskID, err := s.store.Undo(r.Context(), u.HouseholdID, id, u.ID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	t, err := s.store.GetTask(r.Context(), u.HouseholdID, taskID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"task": t})
}
