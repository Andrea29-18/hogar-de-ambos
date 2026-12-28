package httpapi

import (
	"net/http"
	"strconv"
	"time"
)

// parseMonth lee ?month=AAAA-MM (vacío = el mes actual en la zona de la casa).
func parseMonth(w http.ResponseWriter, m string) (time.Time, bool) {
	if m == "" {
		return time.Time{}, true
	}
	t, err := time.Parse("2006-01", m)
	if err != nil {
		writeError(w, http.StatusBadRequest, "month debe ser AAAA-MM")
		return time.Time{}, false
	}
	return t, true
}

// GET /api/scoreboard?month=2026-12 → marcador del mes: puntos ganados,
// penalizaciones, total, premio de cada quien y quién gana (o va ganando).
func (s *Server) scoreboard(w http.ResponseWriter, r *http.Request) {
	month, ok := parseMonth(w, r.URL.Query().Get("month"))
	if !ok {
		return
	}
	s.writeScoreboard(w, r, month)
}

func (s *Server) writeScoreboard(w http.ResponseWriter, r *http.Request, month time.Time) {
	hh := userFrom(r.Context()).HouseholdID
	if err := s.store.ApplyPenalties(r.Context(), hh); err != nil {
		s.fail(w, r, err)
		return
	}
	sb, err := s.store.Scoreboard(r.Context(), hh, month)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, sb)
}

// GET /api/history?year=2026 → meses cerrados del año y cuántos ganó, perdió
// y empató cada quien (el "wrapped").
func (s *Server) history(w http.ResponseWriter, r *http.Request) {
	year := 0
	if y := r.URL.Query().Get("year"); y != "" {
		var err error
		if year, err = strconv.Atoi(y); err != nil || year < 2000 || year > 3000 {
			writeError(w, http.StatusBadRequest, "year inválido")
			return
		}
	}
	hh := userFrom(r.Context()).HouseholdID
	if err := s.store.ApplyPenalties(r.Context(), hh); err != nil {
		s.fail(w, r, err)
		return
	}
	h, err := s.store.History(r.Context(), hh, year)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, h)
}

type prizeInput struct {
	Month       string `json:"month"` // opcional: AAAA-MM, por defecto el actual
	Description string `json:"description"`
}

// PUT /api/me/prize {"description": "Una cena", "month": "2027-01"} → elige lo
// que quiere si gana (vacío = quitarlo). Responde con el marcador de ese mes.
func (s *Server) setPrize(w http.ResponseWriter, r *http.Request) {
	var in prizeInput
	if !decode(w, r, &in) {
		return
	}
	month, ok := parseMonth(w, in.Month)
	if !ok {
		return
	}
	if err := s.store.SetPrize(r.Context(), userFrom(r.Context()).ID, month, in.Description); err != nil {
		s.fail(w, r, err)
		return
	}
	s.writeScoreboard(w, r, month)
}
