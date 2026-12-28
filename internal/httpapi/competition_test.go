package httpapi_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"casa/internal/store"
)

func TestCompetencia(t *testing.T) {
	e, users, st := setup(t)
	ana, beto := users[0], users[1]
	loc, _ := time.LoadLocation("America/Mexico_City") // la misma zona que setup

	var tasks []store.Task
	e.do("GET", "/api/tasks", "", nil, &tasks)
	complete := func(name, as string) {
		t.Helper()
		path := fmt.Sprintf("/api/tasks/%d/complete", find(t, tasks, name).ID)
		if code := e.do("POST", path, as, nil, nil); code != 201 {
			t.Fatalf("%s hace %q = %d", as, name, code)
		}
	}
	board := func() store.Scoreboard {
		t.Helper()
		var sb store.Scoreboard
		if code := e.do("GET", "/api/scoreboard", "", nil, &sb); code != 200 {
			t.Fatalf("GET /api/scoreboard = %d", code)
		}
		return sb
	}
	score := func(sb store.Scoreboard, id int64) store.Score {
		t.Helper()
		for _, sc := range sb.Scores {
			if sc.User.ID == id {
				return sc
			}
		}
		t.Fatalf("no está %d en el marcador", id)
		return store.Score{}
	}

	complete("Lavar ropa", ana.Email)                // 3
	complete("Barrer la casa", ana.Email)            // 1
	complete("Lavar la estufa completa", beto.Email) // 3

	t.Run("marcador del mes en curso", func(t *testing.T) {
		sb := board()
		if sb.Closed || sb.Month != time.Now().In(loc).Format("2006-01") {
			t.Errorf("mes %s closed=%v", sb.Month, sb.Closed)
		}
		a, b := score(sb, ana.ID), score(sb, beto.ID)
		if a.Total != 4 || b.Total != 3 || a.Result != "won" || b.Result != "lost" {
			t.Errorf("Ana %+v, Beto %+v", a, b)
		}
		if sb.Scores[0].User.ID != ana.ID {
			t.Errorf("el marcador no va de mayor a menor: %+v", sb.Scores)
		}
	})

	t.Run("cada quien elige su premio", func(t *testing.T) {
		var sb store.Scoreboard
		if code := e.do("PUT", "/api/me/prize", ana.Email, map[string]string{"description": "  Una cena  "}, &sb); code != 200 {
			t.Fatalf("PUT premio = %d", code)
		}
		if p := score(sb, ana.ID).Prize; p == nil || *p != "Una cena" {
			t.Errorf("premio de Ana = %v", p)
		}
		if p := score(sb, beto.ID).Prize; p != nil {
			t.Errorf("Beto no eligió premio y tiene %q", *p)
		}
		past := time.Now().AddDate(0, -2, 0).Format("2006-01")
		if code := e.do("PUT", "/api/me/prize", ana.Email, map[string]string{"month": past, "description": "x"}, nil); code != 400 {
			t.Errorf("premio de un mes pasado = %d, esperaba 400", code)
		}
		long := map[string]string{"description": strings.Repeat("a", 201)}
		if code := e.do("PUT", "/api/me/prize", ana.Email, long, nil); code != 400 {
			t.Errorf("premio largo = %d, esperaba 400", code)
		}
		e.do("PUT", "/api/me/prize", ana.Email, map[string]string{"description": ""}, &sb)
		if p := score(sb, ana.ID).Prize; p != nil {
			t.Errorf("vacío debería quitar el premio: %q", *p)
		}
	})

	t.Run("empate", func(t *testing.T) {
		complete("Barrer la casa", beto.Email) // 3 + 1 = 4
		sb := board()
		if a, b := score(sb, ana.ID), score(sb, beto.ID); a.Result != "tied" || b.Result != "tied" {
			t.Errorf("Ana %+v, Beto %+v", a, b)
		}
	})

	t.Run("historial", func(t *testing.T) {
		var h store.History
		e.do("GET", "/api/history", "", nil, &h)
		if len(h.Months) != 0 {
			t.Errorf("el mes en curso no debería estar en el historial: %+v", h.Months)
		}

		// Un mes después, el mes de hoy ya está cerrado.
		start := time.Now()
		st.Now = func() time.Time { return start.AddDate(0, 1, 0) }
		t.Cleanup(func() { st.Now = time.Now })
		thisMonth := start.In(loc).Format("2006-01")
		year := start.In(loc).Year()
		if code := e.do("GET", fmt.Sprintf("/api/history?year=%d", year), "", nil, &h); code != 200 {
			t.Fatalf("GET /api/history = %d", code)
		}
		if len(h.Months) != 1 || h.Months[0].Month != thisMonth || !h.Months[0].Closed {
			t.Fatalf("meses: %+v", h.Months)
		}
		if len(h.Records) != 2 {
			t.Fatalf("records: %+v", h.Records)
		}
		for _, r := range h.Records {
			if r.Won+r.Lost+r.Tied != 1 {
				t.Errorf("%s: %+v", r.User.Name, r)
			}
		}
		if code := e.do("GET", "/api/history?year=dos", "", nil, nil); code != 400 {
			t.Errorf("año inválido = %d, esperaba 400", code)
		}
	})
}
