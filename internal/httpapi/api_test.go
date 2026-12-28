// Prueba de integración: levanta la API contra un Postgres real y la usa
// por HTTP, como lo hará el celular. Se salta si no hay TEST_DATABASE_URL.
//
//	.\scripts\go.ps1 test ./...
package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"
	"time"
	_ "time/tzdata"

	"github.com/jackc/pgx/v5/pgxpool"

	"casa/internal/db"
	"casa/internal/httpapi"
	"casa/internal/seed"
	"casa/internal/store"
)

type env struct {
	t   *testing.T
	srv *httptest.Server
}

// setup crea un hogar nuevo (Ana y Beto) y una API en modo desarrollo que
// actúa como Ana; con X-Dev-User se actúa como otra persona.
func setup(t *testing.T) (env, []store.User, *store.Store) {
	t.Helper()
	pool, st, users := newHousehold(t)
	srv := httptest.NewServer(httpapi.New(pool, st, users[0].Email).Routes())
	t.Cleanup(srv.Close)
	return env{t, srv}, users, st
}

func newHousehold(t *testing.T) (*pgxpool.Pool, *store.Store, []store.User) {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL no definido")
	}
	ctx := context.Background()
	pool, err := db.Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	loc, _ := time.LoadLocation("America/Mexico_City")
	st := store.New(pool, loc)

	// Correos únicos por corrida para no chocar con pruebas anteriores.
	sfx := strconv.FormatInt(time.Now().UnixNano(), 36)
	users, err := st.CreateHousehold(ctx, "Prueba", []store.NewUser{
		{Name: "Ana", Email: "ana-" + sfx + "@test", PasswordHash: "!"},
		{Name: "Beto", Email: "beto-" + sfx + "@test", PasswordHash: "!"},
	})
	if err != nil {
		t.Fatal(err)
	}
	return pool, st, users
}

// do hace una petición como `as` (email) y decodifica la respuesta en out.
func (e env) do(method, path, as string, body, out any) int {
	e.t.Helper()
	var r io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, e.srv.URL+path, r)
	if as != "" {
		req.Header.Set("X-Dev-User", as)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer res.Body.Close()
	if out != nil && res.StatusCode < 300 {
		if err := json.NewDecoder(res.Body).Decode(out); err != nil {
			e.t.Fatal(err)
		}
	}
	return res.StatusCode
}

func find(t *testing.T, ts []store.Task, name string) store.Task {
	t.Helper()
	for _, x := range ts {
		if x.Name == name {
			return x
		}
	}
	t.Fatalf("no encontré la tarea %q", name)
	return store.Task{}
}

type completeResp struct {
	CompletionID int64      `json:"completion_id"`
	Task         store.Task `json:"task"`
}

func TestTareas(t *testing.T) {
	e, users, _ := setup(t)
	ana, beto := users[0], users[1]

	var tasks []store.Task
	if code := e.do("GET", "/api/tasks", "", nil, &tasks); code != 200 {
		t.Fatalf("GET /api/tasks = %d", code)
	}

	t.Run("se crean las tareas iniciales", func(t *testing.T) {
		want := 0
		for _, s := range seed.Tasks {
			if s.PerUser {
				want += len(users)
			} else {
				want++
			}
		}
		if len(tasks) != want {
			t.Errorf("hay %d tareas, esperaba %d", len(tasks), want)
		}
		cuarto := find(t, tasks, "Limpiar cuarto de Beto")
		if cuarto.AssignedTo == nil || cuarto.AssignedTo.ID != beto.ID {
			t.Errorf("el cuarto de Beto no está asignado a Beto: %+v", cuarto.AssignedTo)
		}
	})

	ropa := find(t, tasks, "Lavar ropa")

	t.Run("marcar hecha y no duplicar", func(t *testing.T) {
		if ropa.Status.State != "due" {
			t.Fatalf("ropa nueva debería tocar hoy, está %s", ropa.Status.State)
		}
		var res completeResp
		path := fmt.Sprintf("/api/tasks/%d/complete", ropa.ID)
		if code := e.do("POST", path, "", nil, &res); code != 201 {
			t.Fatalf("complete = %d", code)
		}
		if res.Task.Status.State != "done" || res.Task.LastDone == nil || res.Task.LastDone.By != "Ana" {
			t.Errorf("después de completar: %+v / %+v", res.Task.Status, res.Task.LastDone)
		}
		if code := e.do("POST", path, beto.Email, nil, nil); code != 409 {
			t.Errorf("completar dos veces el mismo día = %d, esperaba 409", code)
		}

		undo := fmt.Sprintf("/api/completions/%d", res.CompletionID)
		if code := e.do("DELETE", undo, beto.Email, nil, nil); code != 404 {
			t.Errorf("Beto deshaciendo lo de Ana = %d, esperaba 404", code)
		}
		var after struct{ Task store.Task }
		if code := e.do("DELETE", undo, ana.Email, nil, &after); code != 200 {
			t.Fatalf("deshacer = %d", code)
		}
		if after.Task.Status.State != "due" {
			t.Errorf("después de deshacer está %s", after.Task.Status.State)
		}
	})

	t.Run("barrer dos veces al día", func(t *testing.T) {
		barrer := find(t, tasks, "Barrer la casa")
		path := fmt.Sprintf("/api/tasks/%d/complete", barrer.ID)
		var res completeResp
		e.do("POST", path, ana.Email, nil, &res)
		if res.Task.Status.Count != 1 || res.Task.Status.State != "due" {
			t.Errorf("1a vez: %+v", res.Task.Status)
		}
		e.do("POST", path, beto.Email, nil, &res)
		if res.Task.Status.State != "done" {
			t.Errorf("2a vez: %+v", res.Task.Status)
		}
		if code := e.do("POST", path, ana.Email, nil, nil); code != 409 {
			t.Errorf("3a vez = %d, esperaba 409", code)
		}
	})

	t.Run("crear, editar y archivar", func(t *testing.T) {
		bad := map[string]any{"name": "X", "points": 0, "schedule": map[string]any{"kind": "interval", "every_days": 7}}
		if code := e.do("POST", "/api/tasks", "", bad, nil); code != 400 {
			t.Errorf("puntos 0 = %d, esperaba 400", code)
		}
		in := map[string]any{
			"name": "  Lavar el coche ", "points": 2, "instructions": "Con jabón neutro",
			"schedule": map[string]any{"kind": "windows", "windows": [][]int{{6, 0}}},
		}
		var created store.Task
		if code := e.do("POST", "/api/tasks", "", in, &created); code != 201 {
			t.Fatalf("crear = %d", code)
		}
		if created.Name != "Lavar el coche" {
			t.Errorf("no recortó espacios: %q", created.Name)
		}

		in["points"] = 5
		in["assigned_to"] = beto.ID
		var updated store.Task
		path := fmt.Sprintf("/api/tasks/%d", created.ID)
		if code := e.do("PUT", path, "", in, &updated); code != 200 {
			t.Fatalf("editar = %d", code)
		}
		if updated.Points != 5 || updated.AssignedTo == nil || updated.AssignedTo.Name != "Beto" {
			t.Errorf("editada: %+v", updated)
		}
	})

	t.Run("deshabilitar y reactivar", func(t *testing.T) {
		micro := find(t, tasks, "Limpiar el microondas")
		enabled := fmt.Sprintf("/api/tasks/%d/enabled", micro.ID)

		var before, active, disabled []store.Task
		e.do("GET", "/api/tasks", "", nil, &before)

		var res store.Task
		if code := e.do("PUT", enabled, "", map[string]bool{"enabled": false}, &res); code != 200 || res.Enabled {
			t.Fatalf("deshabilitar = %d, enabled=%v", code, res.Enabled)
		}
		e.do("GET", "/api/tasks", "", nil, &active)
		e.do("GET", "/api/tasks?disabled=1", "", nil, &disabled)
		if len(active) != len(before)-1 || len(disabled) != 1 || disabled[0].ID != micro.ID {
			t.Errorf("activas=%d (antes %d) deshabilitadas=%d", len(active), len(before), len(disabled))
		}
		complete := fmt.Sprintf("/api/tasks/%d/complete", micro.ID)
		if code := e.do("POST", complete, "", nil, nil); code != 404 {
			t.Errorf("completar deshabilitada = %d, esperaba 404", code)
		}
		if code := e.do("PUT", enabled, "", map[string]any{}, nil); code != 400 {
			t.Errorf("sin campo enabled = %d, esperaba 400", code)
		}

		e.do("PUT", enabled, "", map[string]bool{"enabled": true}, &res)
		if !res.Enabled {
			t.Error("no se reactivó")
		}
		if code := e.do("POST", complete, "", nil, nil); code != 201 {
			t.Errorf("completar reactivada = %d", code)
		}
	})

	t.Run("robar una tarea asignada a otra persona", func(t *testing.T) {
		cuarto := find(t, tasks, "Limpiar cuarto de Ana")
		var res completeResp
		path := fmt.Sprintf("/api/tasks/%d/complete", cuarto.ID)
		if code := e.do("POST", path, beto.Email, nil, &res); code != 201 {
			t.Fatalf("Beto haciendo el cuarto de Ana = %d", code)
		}
		if res.Task.LastDone == nil || res.Task.LastDone.By != "Beto" {
			t.Errorf("los puntos deberían ser de Beto: %+v", res.Task.LastDone)
		}
	})

	t.Run("tomar una actividad", func(t *testing.T) {
		estufa := find(t, tasks, "Lavar la estufa completa")
		claim := fmt.Sprintf("/api/tasks/%d/claim", estufa.ID)
		complete := fmt.Sprintf("/api/tasks/%d/complete", estufa.ID)

		var got store.Task
		if code := e.do("POST", claim, beto.Email, nil, &got); code != 200 {
			t.Fatalf("Beto toma la estufa = %d", code)
		}
		if got.ClaimedBy == nil || got.ClaimedBy.ID != beto.ID {
			t.Fatalf("claimed_by = %+v", got.ClaimedBy)
		}
		if code := e.do("POST", claim, beto.Email, nil, nil); code != 200 {
			t.Errorf("tomarla otra vez uno mismo = %d, esperaba 200", code)
		}
		if code := e.do("POST", claim, ana.Email, nil, nil); code != 409 {
			t.Errorf("Ana toma la de Beto = %d, esperaba 409", code)
		}

		// Ana se la roba: el claim de Beto deja de contar...
		var res completeResp
		if code := e.do("POST", complete, ana.Email, nil, &res); code != 201 {
			t.Fatalf("Ana la hace = %d", code)
		}
		if res.Task.ClaimedBy != nil {
			t.Errorf("después de hacerla sigue tomada por %+v", res.Task.ClaimedBy)
		}
		if code := e.do("POST", claim, ana.Email, nil, nil); code != 409 {
			t.Errorf("tomar una ya hecha = %d, esperaba 409", code)
		}
		// ...pero si Ana deshace su "Hecho", vuelve a ser de Beto.
		var after struct{ Task store.Task }
		e.do("DELETE", fmt.Sprintf("/api/completions/%d", res.CompletionID), ana.Email, nil, &after)
		if after.Task.ClaimedBy == nil || after.Task.ClaimedBy.ID != beto.ID {
			t.Errorf("después de deshacer claimed_by = %+v", after.Task.ClaimedBy)
		}

		cuarto := find(t, tasks, "Limpiar cuarto de Ana")
		if code := e.do("POST", fmt.Sprintf("/api/tasks/%d/claim", cuarto.ID), beto.Email, nil, nil); code != 409 {
			t.Errorf("tomar una asignada = %d, esperaba 409", code)
		}
	})

	t.Run("otro hogar no ve mis tareas", func(t *testing.T) {
		otro, _, _ := setup(t)
		path := fmt.Sprintf("/api/tasks/%d/complete", ropa.ID)
		if code := otro.do("POST", path, "", nil, nil); code != 404 {
			t.Errorf("completar tarea ajena = %d, esperaba 404", code)
		}
	})
}
