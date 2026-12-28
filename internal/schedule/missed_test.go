package schedule

import (
	"slices"
	"testing"
	"time"
)

func TestMissed(t *testing.T) {
	trapear := Schedule{Kind: Interval, EveryDays: 1}
	ropa := Schedule{Kind: Interval, EveryDays: 3, GraceDays: 1}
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

		{"ropa: dentro de la tolerancia", ropa, []time.Time{d(17)}, 18, 20, nil},
		{"ropa: termina la tolerancia sin hacerse", ropa, []time.Time{d(17)}, 18, 21, []int{21}},
		{"ropa: vence el 22 (3 + 1 días)", ropa, []time.Time{d(18)}, 19, 22, []int{22}},
		{"ropa: hecha el día del vencimiento llega a tiempo", ropa, []time.Time{d(18), d(22)}, 19, 25, nil},
		{"ropa: vuelve a penalizar cada 3 días", ropa, []time.Time{d(10)}, 14, 23, []int{14, 17, 20, 23}},
		{"ropa: solo cuenta desde from", ropa, []time.Time{d(10)}, 18, 23, []int{20, 23}},
		{"ropa nunca hecha: cuenta desde que se creó", ropa, nil, 2, 9, []int{5, 8}},
		{"hacerla antes de tiempo no penaliza", ropa, []time.Time{d(18), d(19), d(20)}, 19, 23, nil},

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
	ropa := Schedule{Kind: Interval, EveryDays: 3, GraceDays: 1}
	if got := Evaluate(ropa, nil, d(1), d(5)); got.State != Due {
		t.Errorf("el día 4 tras crearla: %s, esperaba due", got.State)
	}
	if got := Evaluate(ropa, nil, d(1), d(6)); got.State != Overdue {
		t.Errorf("el día 5 tras crearla: %s, esperaba overdue (ya penalizó)", got.State)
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
