package httpapi_test

import (
	"fmt"
	"testing"
	"time"

	"casa/internal/store"
)

func TestPenalizaciones(t *testing.T) {
	e, users, st := setup(t)
	ana, beto := users[0], users[1]

	var tasks []store.Task
	e.do("GET", "/api/tasks", "", nil, &tasks)
	trapear := find(t, tasks, "Trapear la casa") // diaria, 3 puntos
	barrer := find(t, tasks, "Barrer la casa")   // 2 al día, 1 punto
	cuarto := find(t, tasks, "Limpiar cuarto de Ana")

	if code := e.do("POST", fmt.Sprintf("/api/tasks/%d/claim", trapear.ID), beto.Email, nil, nil); code != 200 {
		t.Fatalf("Beto toma trapear = %d", code)
	}

	// Hoy no se cobra nada: el día de creación nunca penaliza.
	if ps := penalties(t, e, time.Now().In(time.UTC)); len(ps) != 0 {
		t.Fatalf("el primer día hay %d penalizaciones", len(ps))
	}

	// Pasan 2 días sin hacer nada: ayer (mañana, visto desde hoy) venció.
	loc, _ := time.LoadLocation("America/Mexico_City") // la misma zona que setup
	start := time.Now().In(loc)
	st.Now = func() time.Time { return start.AddDate(0, 0, 2) }
	t.Cleanup(func() { st.Now = time.Now })
	missedDay := start.AddDate(0, 0, 1)

	e.do("GET", "/api/tasks", "", nil, &tasks)
	if s := find(t, tasks, "Trapear la casa").Status.State; s != "overdue" {
		t.Errorf("trapear sin hacer en 2 días está %s", s)
	}
	ps := penalties(t, e, missedDay)
	day := missedDay.Format("2006-01-02")

	t.Run("la tomada solo penaliza a quien la tomó, y el doble por diaria", func(t *testing.T) {
		got := of(ps, trapear.ID)
		if len(got) != 1 || got[0].User.ID != beto.ID || got[0].Points != 6 || got[0].Day != day {
			t.Errorf("trapear: %+v", got)
		}
	})
	t.Run("la que nadie tomó penaliza a todos", func(t *testing.T) {
		got := of(ps, barrer.ID)
		if len(got) != 2 || got[0].Points != 2 {
			t.Fatalf("barrer: %+v", got)
		}
		if ids := []int64{got[0].User.ID, got[1].User.ID}; !(ids[0] == ana.ID && ids[1] == beto.ID) {
			t.Errorf("barrer debería penalizar a Ana y Beto: %+v", got)
		}
	})
	t.Run("la que aún tiene tiempo no penaliza", func(t *testing.T) {
		if got := of(ps, cuarto.ID); len(got) != 0 {
			t.Errorf("cuarto: %+v", got)
		}
	})
	t.Run("revisar otra vez no cobra doble", func(t *testing.T) {
		e.do("GET", "/api/tasks", "", nil, nil)
		if again := penalties(t, e, missedDay); len(again) != len(ps) {
			t.Errorf("antes %d, ahora %d", len(ps), len(again))
		}
	})
	t.Run("otro día más, otra penalización", func(t *testing.T) {
		st.Now = func() time.Time { return start.AddDate(0, 0, 3) }
		next := start.AddDate(0, 0, 2)
		got := of(penalties(t, e, next), trapear.ID)
		found := false
		for _, p := range got {
			found = found || p.Day == next.Format("2006-01-02")
		}
		if !found {
			t.Errorf("trapear no penalizó el %s: %+v", next.Format("2006-01-02"), got)
		}
	})
	t.Run("mes inválido", func(t *testing.T) {
		if code := e.do("GET", "/api/penalties?month=diciembre", "", nil, nil); code != 400 {
			t.Errorf("= %d, esperaba 400", code)
		}
	})
}

func penalties(t *testing.T, e env, month time.Time) []store.Penalty {
	t.Helper()
	var ps []store.Penalty
	if code := e.do("GET", "/api/penalties?month="+month.Format("2006-01"), "", nil, &ps); code != 200 {
		t.Fatalf("GET /api/penalties = %d", code)
	}
	return ps
}

func of(ps []store.Penalty, taskID int64) []store.Penalty {
	var out []store.Penalty
	for _, p := range ps {
		if p.TaskID == taskID {
			out = append(out, p)
		}
	}
	return out
}
