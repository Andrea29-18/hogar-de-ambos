package httpapi

import (
	"net/http"

	"casa/internal/store"
)

// GET /api/tasks → todas las tareas con su estado de hoy, ya ordenadas.
func (s *Server) listTasks(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r.Context())
	ts, err := s.store.ListTasks(r.Context(), u.HouseholdID)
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

// DELETE /api/tasks/{id}
func (s *Server) deleteTask(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := s.store.ArchiveTask(r.Context(), userFrom(r.Context()).HouseholdID, id); err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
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
