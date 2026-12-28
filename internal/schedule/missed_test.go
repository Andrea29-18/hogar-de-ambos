package schedule

import (
	"slices"
	"testing"
	"time"
)

func TestMissed(t *testing.T) {
	trapear := Schedule{Kind: Interval, EveryDays: 1}
	ropa := Schedule{Kind: Interval, EveryDays: 3}
	barrer := Schedule{Kind: TimesPerDay, TimesPerDay: 2}
	lavaderos := Schedule{Kind: Windows, Windows: [][]time.Weekday{weekend}}
	basura := Schedule{Kind: Windows, Windows: [][]time.Weekday{weekdays, weekend}}

	// Fechas de diciembre 2026; el 21 es lunes. Todas creadas el 1.
	tests := []struct {
		name     string
		s        Schedule
		done     []time.Time
		from, to int
		want     []int // días del mes que penalizan
	}{
		{"trapear hecho a diario", trapear, []time.Time{d(20), d(21), d(22)}, 21, 22, nil},
		{"trapear: falta un día", trapear, []time.Time{d(20)}, 21, 21, []int{21}},
		{"trapear: cada día sin hacer cuenta", trapear, []time.Time{d(20)}, 21, 23, []int{21, 22, 23}},
		{"trapear: hecho el 22 corta la racha", trapear, []time.Time{d(20), d(22)}, 21, 23, []int{21, 23}},

		{"ropa: aún le toca el día 20", ropa, []time.Time{d(17)}, 18, 19, nil},
		{"ropa: sin tolerancia, si pasa el día penaliza", ropa, []time.Time{d(17)}, 18, 20, []int{20}},
		{"ropa: hecha el día del vencimiento llega a tiempo", ropa, []time.Time{d(18), d(21)}, 19, 23, nil},
		{"ropa: vuelve a penalizar cada 3 días", ropa, []time.Time{d(10)}, 13, 23, []int{13, 16, 19, 22}},
		{"ropa: solo cuenta desde from", ropa, []time.Time{d(10)}, 18, 23, []int{19, 22}},
		{"ropa nunca hecha: cuenta desde que se creó", ropa, nil, 2, 9, []int{4, 7}},
		{"hacerla antes de tiempo no penaliza", ropa, []time.Time{d(18), d(19), d(20)}, 19, 22, nil},

		{"barrer: 1 de 2 penaliza", barrer, []time.Time{d(21), d(22), d(22)}, 21, 22, []int{21}},

		{"lavaderos hechos el sábado", lavaderos, []time.Time{d(26)}, 21, 27, nil},
		{"lavaderos sin hacer: vence el domingo", lavaderos, []time.Time{d(20)}, 21, 27, []int{27}},
		{"basura: el viernes y el domingo", basura, nil, 21, 27, []int{25, 27}},
		{"basura: bajada el martes", basura, []time.Time{d(22)}, 21, 27, []int{27}},

		{"a demanda nunca penaliza", Schedule{Kind: OnDemand}, nil, 1, 31, nil},
		{"rango vacío", trapear, nil, 22, 21, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var got []int
			for _, m := range Missed(tc.s, tc.done, d(1), d(tc.from), d(tc.to)) {
				got = append(got, m.Day())
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestEvaluateNuncaHecha(t *testing.T) {
	ropa := Schedule{Kind: Interval, EveryDays: 3}
	if got := Evaluate(ropa, nil, d(1), d(4)); got.State != Due {
		t.Errorf("3 días después de crearla: %s, esperaba due", got.State)
	}
	if got := Evaluate(ropa, nil, d(1), d(5)); got.State != Overdue {
		t.Errorf("4 días después de crearla: %s, esperaba overdue (ya penalizó)", got.State)
	}
}

func TestIsDaily(t *testing.T) {
	for _, tc := range []struct {
		s    Schedule
		want bool
	}{
		{Schedule{Kind: Interval, EveryDays: 1}, true},
		{Schedule{Kind: TimesPerDay, TimesPerDay: 2}, true},
		{Schedule{Kind: Interval, EveryDays: 7}, false},
		{Schedule{Kind: Windows, Windows: [][]time.Weekday{weekend}}, false},
	} {
		if got := tc.s.IsDaily(); got != tc.want {
			t.Errorf("%+v: got %v", tc.s, got)
		}
	}
}
