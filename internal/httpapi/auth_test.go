package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"testing"

	"casa/internal/auth"
	"casa/internal/httpapi"
	"casa/internal/store"
)

// device simula un celular: un cliente HTTP con su propio frasco de cookies.
type device struct {
	t      *testing.T
	base   string
	client *http.Client
}

func newDevice(t *testing.T, base string) device {
	jar, _ := cookiejar.New(nil)
	return device{t, base, &http.Client{Jar: jar}}
}

func (d device) do(method, path string, body, out any) (int, *http.Response) {
	d.t.Helper()
	var b []byte
	if body != nil {
		b, _ = json.Marshal(body)
	}
	req, _ := http.NewRequest(method, d.base+path, bytes.NewReader(b))
	res, err := d.client.Do(req)
	if err != nil {
		d.t.Fatal(err)
	}
	defer res.Body.Close()
	if out != nil && res.StatusCode < 300 {
		if err := json.NewDecoder(res.Body).Decode(out); err != nil {
			d.t.Fatal(err)
		}
	}
	return res.StatusCode, res
}

func (d device) login(email, pw string) int {
	d.t.Helper()
	code, _ := d.do("POST", "/api/login", map[string]string{"email": email, "password": pw}, nil)
	return code
}

func TestLogin(t *testing.T) {
	pool, st, users := newHousehold(t)
	ana, beto := users[0], users[1]
	ctx := context.Background()
	for _, u := range users {
		hash, err := auth.HashPassword("inicial-123")
		if err != nil {
			t.Fatal(err)
		}
		if err := st.SetPassword(ctx, u.ID, hash, nil); err != nil {
			t.Fatal(err)
		}
	}
	// Sin DEV_USER_EMAIL: como en producción.
	srv := httptest.NewServer(httpapi.New(pool, st, "").Routes())
	t.Cleanup(srv.Close)

	t.Run("sin sesión no hay acceso", func(t *testing.T) {
		d := newDevice(t, srv.URL)
		if code, _ := d.do("GET", "/api/me", nil, nil); code != 401 {
			t.Errorf("GET /api/me sin sesión = %d, esperaba 401", code)
		}
		if code, _ := d.do("GET", "/api/tasks", nil, nil); code != 401 {
			t.Errorf("GET /api/tasks sin sesión = %d, esperaba 401", code)
		}
	})

	t.Run("credenciales incorrectas", func(t *testing.T) {
		d := newDevice(t, srv.URL)
		if code := d.login(beto.Email, "otra-cosa-123"); code != 401 {
			t.Errorf("contraseña incorrecta = %d, esperaba 401", code)
		}
		if code := d.login("nadie@test", "inicial-123"); code != 401 {
			t.Errorf("correo inexistente = %d, esperaba 401", code)
		}
	})

	t.Run("entrar, usar la API y salir", func(t *testing.T) {
		d := newDevice(t, srv.URL)
		code, res := d.do("POST", "/api/login", map[string]string{"email": "  " + ana.Email + " ", "password": "inicial-123"}, nil)
		if code != 200 {
			t.Fatalf("login = %d", code)
		}
		var c *http.Cookie
		for _, x := range res.Cookies() {
			if x.Name == "sesion" {
				c = x
			}
		}
		if c == nil || !c.HttpOnly || c.SameSite != http.SameSiteLaxMode {
			t.Errorf("cookie de sesión inesperada: %+v", c)
		}

		var me store.User
		if code, _ := d.do("GET", "/api/me", nil, &me); code != 200 || me.ID != ana.ID {
			t.Errorf("GET /api/me = %d %+v, esperaba a Ana", code, me)
		}
		var tasks []store.Task
		if code, _ := d.do("GET", "/api/tasks", nil, &tasks); code != 200 || len(tasks) == 0 {
			t.Errorf("GET /api/tasks con sesión = %d (%d tareas)", code, len(tasks))
		}

		if code, _ := d.do("POST", "/api/logout", nil, nil); code != 204 {
			t.Errorf("logout = %d", code)
		}
		if code, _ := d.do("GET", "/api/me", nil, nil); code != 401 {
			t.Errorf("después de salir GET /api/me = %d, esperaba 401", code)
		}
	})

	t.Run("cambiar contraseña cierra las otras sesiones", func(t *testing.T) {
		cel, compu := newDevice(t, srv.URL), newDevice(t, srv.URL)
		if cel.login(beto.Email, "inicial-123") != 200 || compu.login(beto.Email, "inicial-123") != 200 {
			t.Fatal("no pude iniciar sesión")
		}
		change := func(cur, nw string) int {
			code, _ := cel.do("PUT", "/api/me/password", map[string]string{"current": cur, "new": nw}, nil)
			return code
		}
		if code := change("equivocada-1", "nueva-segura-1"); code != 403 {
			t.Errorf("con la actual incorrecta = %d, esperaba 403", code)
		}
		if code := change("inicial-123", "corta"); code != 400 {
			t.Errorf("con una nueva muy corta = %d, esperaba 400", code)
		}
		if code := change("inicial-123", "nueva-segura-1"); code != 204 {
			t.Fatalf("cambio válido = %d", code)
		}
		if code, _ := cel.do("GET", "/api/me", nil, nil); code != 200 {
			t.Errorf("el dispositivo que la cambió perdió la sesión: %d", code)
		}
		if code, _ := compu.do("GET", "/api/me", nil, nil); code != 401 {
			t.Errorf("el otro dispositivo sigue con sesión: %d", code)
		}
		d := newDevice(t, srv.URL)
		if code := d.login(beto.Email, "inicial-123"); code != 401 {
			t.Errorf("la contraseña vieja todavía sirve: %d", code)
		}
		if code := d.login(beto.Email, "nueva-segura-1"); code != 200 {
			t.Errorf("la contraseña nueva no sirve: %d", code)
		}
	})

	t.Run("demasiados intentos", func(t *testing.T) {
		d := newDevice(t, srv.URL)
		for i := 0; i < 5; i++ {
			if code := d.login(ana.Email, "mala-mala-1"); code != 401 {
				t.Fatalf("intento %d = %d, esperaba 401", i+1, code)
			}
		}
		if code := d.login(ana.Email, "inicial-123"); code != 429 {
			t.Errorf("tras 5 fallos, con la correcta = %d, esperaba 429", code)
		}
	})
}
