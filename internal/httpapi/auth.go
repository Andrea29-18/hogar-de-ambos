package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync"
	"time"

	"casa/internal/auth"
	"casa/internal/store"
)

// cookieName es la cookie de sesión. Es HttpOnly (el JavaScript de la página
// no puede leerla) y SameSite=Lax (otros sitios no pueden mandar peticiones
// que la incluyan, lo que protege contra CSRF en POST/PUT/DELETE).
const cookieName = "sesion"

// ctxKey es un tipo privado para guardar el usuario en el context.
// Usar un tipo propio (y no un string) evita choques con otros paquetes.
type ctxKey struct{}

func userFrom(ctx context.Context) store.User {
	return ctx.Value(ctxKey{}).(store.User)
}

// requireUser es un "middleware": envuelve un handler y solo lo llama si
// hay un usuario. Lo busca en la cookie de sesión; si no hay cookie y está
// activo el modo desarrollo, usa DEV_USER_EMAIL (o el header X-Dev-User).
func (s *Server) requireUser(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, err := s.currentUser(r)
		switch {
		case errors.Is(err, store.ErrNotFound):
			writeError(w, http.StatusUnauthorized, "inicia sesión")
			return
		case err != nil:
			s.fail(w, r, err)
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, u)))
	}
}

func (s *Server) currentUser(r *http.Request) (store.User, error) {
	if c, err := r.Cookie(cookieName); err == nil {
		return s.store.UserBySession(r.Context(), auth.HashToken(c.Value))
	}
	if s.devUser == "" {
		return store.User{}, store.ErrNotFound
	}
	email := r.Header.Get("X-Dev-User")
	if email == "" {
		email = s.devUser
	}
	return s.store.UserByEmail(r.Context(), email)
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, userFrom(r.Context()))
}

type loginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var in loginInput
	if !decode(w, r, &in) {
		return
	}
	email := strings.ToLower(strings.TrimSpace(in.Email))
	if !s.attempts.allow(email) {
		writeError(w, http.StatusTooManyRequests, "demasiados intentos; espera unos minutos")
		return
	}

	u, hash, err := s.store.Credentials(r.Context(), email)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		s.fail(w, r, err)
		return
	}
	// Con correo inexistente hash queda vacío y CheckPassword tarda lo mismo:
	// la respuesta no revela qué correos están registrados.
	if !auth.CheckPassword(hash, in.Password) {
		s.attempts.fail(email)
		writeError(w, http.StatusUnauthorized, "correo o contraseña incorrectos")
		return
	}
	s.attempts.reset(email)

	token, tokenHash := auth.NewToken()
	if err := s.store.CreateSession(r.Context(), u.ID, tokenHash); err != nil {
		s.fail(w, r, err)
		return
	}
	setSessionCookie(w, r, token, store.SessionTTL)
	writeJSON(w, http.StatusOK, u)
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(cookieName); err == nil {
		if err := s.store.DeleteSession(r.Context(), auth.HashToken(c.Value)); err != nil {
			s.fail(w, r, err)
			return
		}
	}
	setSessionCookie(w, r, "", -1) // MaxAge negativo: el navegador la borra
	w.WriteHeader(http.StatusNoContent)
}

type passwordInput struct {
	Current string `json:"current"`
	New     string `json:"new"`
}

// changePassword cambia la contraseña propia. Pide la actual para que nadie
// la cambie con un celular desbloqueado, y cierra las demás sesiones.
func (s *Server) changePassword(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r.Context())
	var in passwordInput
	if !decode(w, r, &in) {
		return
	}
	key := "id:" + u.Email
	if !s.attempts.allow(key) {
		writeError(w, http.StatusTooManyRequests, "demasiados intentos; espera unos minutos")
		return
	}
	hash, err := s.store.PasswordHash(r.Context(), u.ID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if !auth.CheckPassword(hash, in.Current) {
		s.attempts.fail(key)
		writeError(w, http.StatusForbidden, "la contraseña actual no es correcta")
		return
	}
	s.attempts.reset(key)

	newHash, err := auth.HashPassword(in.New)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	var keep []byte
	if c, err := r.Cookie(cookieName); err == nil {
		keep = auth.HashToken(c.Value)
	}
	if err := s.store.SetPassword(r.Context(), u.ID, newHash, keep); err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func setSessionCookie(w http.ResponseWriter, r *http.Request, token string, ttl time.Duration) {
	maxAge := int(ttl.Seconds())
	if ttl < 0 {
		maxAge = -1
	}
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		// En producción (Render) la API va detrás de un proxy con HTTPS;
		// en local es HTTP y una cookie Secure no se guardaría.
		Secure: r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https",
	})
}

// limiter cuenta intentos fallidos por clave (el correo) para frenar a
// quien pruebe contraseñas: tras maxFails en la ventana, responde 429.
// Vive en memoria: con una sola instancia del servidor es suficiente.
type limiter struct {
	mu    sync.Mutex
	fails map[string][]time.Time
	now   func() time.Time
}

const (
	maxFails   = 5
	failWindow = 15 * time.Minute
)

func newLimiter() *limiter {
	return &limiter{fails: map[string][]time.Time{}, now: time.Now}
}

func (l *limiter) recent(key string) []time.Time {
	cutoff := l.now().Add(-failWindow)
	kept := l.fails[key][:0]
	for _, t := range l.fails[key] {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	if len(kept) == 0 {
		delete(l.fails, key)
		return nil
	}
	l.fails[key] = kept
	return kept
}

func (l *limiter) allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.recent(key)) < maxFails
}

func (l *limiter) fail(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.fails[key] = append(l.recent(key), l.now())
	if len(l.fails) > 1000 { // limpieza para que el mapa no crezca sin fin
		for k := range l.fails {
			l.recent(k)
		}
	}
}

func (l *limiter) reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.fails, key)
}
