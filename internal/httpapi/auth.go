package httpapi

import (
	"context"
	"net/http"

	"casa/internal/store"
)

// ctxKey es un tipo privado para guardar el usuario en el context.
// Usar un tipo propio (y no un string) evita choques con otros paquetes.
type ctxKey struct{}

func userFrom(ctx context.Context) store.User {
	return ctx.Value(ctxKey{}).(store.User)
}

// requireUser es un "middleware": envuelve un handler y solo lo llama si
// hay un usuario. TEMPORAL: en desarrollo toma el usuario de DEV_USER_EMAIL
// (o del header X-Dev-User para probar como la otra persona). En el paso 4
// se cambia por sesiones con cookie y ningún handler se entera.
func (s *Server) requireUser(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.devUser == "" {
			writeError(w, http.StatusUnauthorized, "inicia sesión")
			return
		}
		email := r.Header.Get("X-Dev-User")
		if email == "" {
			email = s.devUser
		}
		u, err := s.store.UserByEmail(r.Context(), email)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "usuario de desarrollo no encontrado: "+email)
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, u)))
	}
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, userFrom(r.Context()))
}
