package schedule

import (
	"testing"
	"time"
)

// d crea una fecha a mediodía. 2026-12-21 es lunes.
func d(day int) time.Time { return time.Date(2026, 12, day, 12, 0, 0, 0, time.UTC) }

var (
	weekdays = []time.Weekday{time.Monday, time.Tuesday, time.Wednesday, time.Thursday, time.Friday}
	weekend  = []time.Weekday{time.Saturday, time.Sunday}
)

// Pruebas "table-driven": el estilo idiomático de Go. Cada fila es un caso.
func TestEvaluate(t *testing.T) {
	ropa := Schedule{Kind: Interval, EveryDays: 3}
	barrer := Schedule{Kind: TimesPerDay, TimesPerDay: 2}
	lavaderos := Schedule{Kind: Windows, Windows: [][]time.Weekday{weekend}}
	basura := Schedule{Kind: Windows, Windows: [][]time.Weekday{weekdays, weekend}}

	tests := []struct {
		name  string
		s     Schedule
		done  []time.Time
		now   time.Time
		state State
		dueIn int
	}{
		{"ropa nunca lavada", ropa, nil, d(21), Due, 0},
		{"ropa lavada hoy", ropa, []time.Time{d(21)}, d(21), Done, 3},
		{"ropa hace 2 días", ropa, []time.Time{d(19)}, d(21), Upcoming, 1},
		{"ropa hace 3 días: toca", ropa, []time.Time{d(18)}, d(21), Due, 0},
		{"ropa hace 4 días: atrasada (sin tolerancia)", ropa, []time.Time{d(17)}, d(21), Overdue, -1},
		{"ropa hace 5 días: más atrasada", ropa, []time.Time{d(16)}, d(21), Overdue, -2},
		{"usa la última vez, no la primera", ropa, []time.Time{d(10), d(20)}, d(21), Upcoming, 2},

		{"barrer 0 de 2", barrer, nil, d(21), Due, 0},
		{"barrer 1 de 2", barrer, []time.Time{d(21)}, d(21), Due, 0},
		{"barrer ayer no cuenta", barrer, []time.Time{d(20), d(20)}, d(21), Due, 0},
		{"barrer 2 de 2", barrer, []time.Time{d(21), d(21)}, d(21), Done, 0},

		{"lavaderos el lunes: faltan 5 días", lavaderos, nil, d(21), Upcoming, 5},
		{"lavaderos el sábado", lavaderos, nil, d(26), Due, 0},
		{"lavaderos hechos el sábado, domingo", lavaderos, []time.Time{d(26)}, d(27), Done, 0},
		{"lavaderos del finde pasado no cuentan", lavaderos, []time.Time{d(20)}, d(26), Due, 0},

		{"basura entre semana pendiente", basura, nil, d(23), Due, 0},
		{"basura bajada el lunes, miércoles", basura, []time.Time{d(21)}, d(23), Done, 0},
		{"basura: lo del lunes no cubre el finde", basura, []time.Time{d(21)}, d(26), Due, 0},

		{"a demanda", Schedule{Kind: OnDemand}, nil, d(21), Optional, 0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Evaluate(tc.s, tc.done, time.Time{}, tc.now)
			if got.State != tc.state || got.DueIn != tc.dueIn {
				t.Errorf("got %s (dueIn %d), want %s (dueIn %d)", got.State, got.DueIn, tc.state, tc.dueIn)
			}
		})
	}
}

func TestBarrerProgreso(t *testing.T) {
	got := Evaluate(Schedule{Kind: TimesPerDay, TimesPerDay: 2}, []time.Time{d(21)}, time.Time{}, d(21))
	if got.Count != 1 || got.Needed != 2 {
		t.Errorf("got %d/%d, want 1/2", got.Count, got.Needed)
	}
}
