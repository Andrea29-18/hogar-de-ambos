package schedule

import (
	"testing"
	"time"
)

func TestValidate(t *testing.T) {
	tests := []struct {
		name string
		s    Schedule
		ok   bool
	}{
		{"cada 3 días", Schedule{Kind: Interval, EveryDays: 3, GraceDays: 1}, true},
		{"cada 0 días", Schedule{Kind: Interval}, false},
		{"tolerancia mayor que intervalo", Schedule{Kind: Interval, EveryDays: 2, GraceDays: 3}, false},
		{"2 veces al día", Schedule{Kind: TimesPerDay, TimesPerDay: 2}, true},
		{"0 veces al día", Schedule{Kind: TimesPerDay}, false},
		{"fin de semana", Schedule{Kind: Windows, Windows: [][]time.Weekday{weekend}}, true},
		{"sin ventanas", Schedule{Kind: Windows}, false},
		{"ventana vacía", Schedule{Kind: Windows, Windows: [][]time.Weekday{{}}}, false},
		{"día 9", Schedule{Kind: Windows, Windows: [][]time.Weekday{{9}}}, false},
		{"día repetido", Schedule{Kind: Windows, Windows: [][]time.Weekday{weekend, {time.Sunday}}}, false},
		{"a demanda", Schedule{Kind: OnDemand}, true},
		{"tipo raro", Schedule{Kind: "mensual"}, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.s.Validate(); (err == nil) != tc.ok {
				t.Errorf("Validate() = %v, ok esperado = %v", err, tc.ok)
			}
		})
	}
}
