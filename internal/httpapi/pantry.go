package httpapi

import (
	"net/http"

	"casa/internal/store"
)

// Decisión de diseño: todo cambio en la despensa responde con la despensa
// completa. Es pequeña (decenas de productos), y así el celular solo
// vuelve a pintar lo que recibe, sin llevar la cuenta de cada cambio.
func (s *Server) respondPantry(w http.ResponseWriter, r *http.Request, err error, status int) {
	if err != nil {
		s.fail(w, r, err)
		return
	}
	p, err := s.store.Pantry(r.Context(), userFrom(r.Context()).HouseholdID, "")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, status, p)
}

// GET /api/pantry?q=arroz → "¿dónde está el arroz?"
func (s *Server) getPantry(w http.ResponseWriter, r *http.Request) {
	p, err := s.store.Pantry(r.Context(), userFrom(r.Context()).HouseholdID, r.URL.Query().Get("q"))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

// GET /api/shopping → lo que queda poco o se acabó, por lugar.
func (s *Server) getShopping(w http.ResponseWriter, r *http.Request) {
	p, err := s.store.Shopping(r.Context(), userFrom(r.Context()).HouseholdID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

// ── Lugares ───────────────────────────────────────────────────────────

func (s *Server) createPlace(w http.ResponseWriter, r *http.Request) {
	var in store.PlaceInput
	if !decode(w, r, &in) {
		return
	}
	err := s.store.CreatePlace(r.Context(), userFrom(r.Context()).HouseholdID, in)
	s.respondPantry(w, r, err, http.StatusCreated)
}

func (s *Server) updatePlace(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	var in store.PlaceInput
	if !ok || !decode(w, r, &in) {
		return
	}
	err := s.store.UpdatePlace(r.Context(), userFrom(r.Context()).HouseholdID, id, in)
	s.respondPantry(w, r, err, http.StatusOK)
}

// PUT /api/places/{id}/enabled  {"enabled": false} → deshabilitar (nunca se borra)
func (s *Server) setPlaceEnabled(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	enabled, ok := decodeEnabled(w, r)
	if !ok {
		return
	}
	err := s.store.SetPlaceEnabled(r.Context(), userFrom(r.Context()).HouseholdID, id, enabled)
	s.respondPantry(w, r, err, http.StatusOK)
}

// ── Ubicaciones ───────────────────────────────────────────────────────

type nameInput struct {
	Name string `json:"name"`
}

// POST /api/places/{id}/spots
func (s *Server) createSpot(w http.ResponseWriter, r *http.Request) {
	placeID, ok := pathID(w, r)
	var in nameInput
	if !ok || !decode(w, r, &in) {
		return
	}
	err := s.store.CreateSpot(r.Context(), userFrom(r.Context()).HouseholdID, placeID, in.Name)
	s.respondPantry(w, r, err, http.StatusCreated)
}

func (s *Server) updateSpot(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	var in nameInput
	if !ok || !decode(w, r, &in) {
		return
	}
	err := s.store.UpdateSpot(r.Context(), userFrom(r.Context()).HouseholdID, id, in.Name)
	s.respondPantry(w, r, err, http.StatusOK)
}

func (s *Server) deleteSpot(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	err := s.store.DeleteSpot(r.Context(), userFrom(r.Context()).HouseholdID, id)
	s.respondPantry(w, r, err, http.StatusOK)
}

// ── Productos ─────────────────────────────────────────────────────────

func (s *Server) createProduct(w http.ResponseWriter, r *http.Request) {
	var in store.ProductInput
	if !decode(w, r, &in) {
		return
	}
	u := userFrom(r.Context())
	err := s.store.CreateProduct(r.Context(), u.HouseholdID, u.ID, in)
	s.respondPantry(w, r, err, http.StatusCreated)
}

func (s *Server) updateProduct(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	var in store.ProductInput
	if !ok || !decode(w, r, &in) {
		return
	}
	if in.Status != "" {
		writeError(w, http.StatusBadRequest, "el estado se cambia con PUT /api/products/{id}/status")
		return
	}
	err := s.store.UpdateProduct(r.Context(), userFrom(r.Context()).HouseholdID, id, in)
	s.respondPantry(w, r, err, http.StatusOK)
}

// PUT /api/products/{id}/status  {"status": "ok" | "low" | "out"}
func (s *Server) setProductStatus(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	var in struct {
		Status string `json:"status"`
	}
	if !ok || !decode(w, r, &in) {
		return
	}
	u := userFrom(r.Context())
	err := s.store.SetProductStatus(r.Context(), u.HouseholdID, u.ID, id, in.Status)
	s.respondPantry(w, r, err, http.StatusOK)
}

func (s *Server) deleteProduct(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	err := s.store.DeleteProduct(r.Context(), userFrom(r.Context()).HouseholdID, id)
	s.respondPantry(w, r, err, http.StatusOK)
}
