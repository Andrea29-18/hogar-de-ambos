package httpapi

import "net/http"

// GET /api/household → nombre del hogar, integrantes y si se ve el marcador.
func (s *Server) getHousehold(w http.ResponseWriter, r *http.Request) {
	h, err := s.store.Household(r.Context(), userFrom(r.Context()).HouseholdID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, h)
}

// PUT /api/household/scoreboard  {"enabled": false} → ocultar el marcador a
// todo el hogar. Los puntos se siguen contando.
func (s *Server) setShowScoreboard(w http.ResponseWriter, r *http.Request) {
	enabled, ok := decodeEnabled(w, r)
	if !ok {
		return
	}
	h, err := s.store.SetShowScoreboard(r.Context(), userFrom(r.Context()).HouseholdID, enabled)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, h)
}
