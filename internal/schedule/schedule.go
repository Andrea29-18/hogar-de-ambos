// Package schedule decide si una tarea "toca", está "atrasada" o ya está "hecha".
//
// Es lógica pura: no sabe nada de HTTP ni de la base de datos. Recibe la
// regla de la tarea, las fechas en que se hizo y "ahora", y devuelve un Status.
// Por eso es fácil de probar (ver schedule_test.go).
package schedule

import (
	"slices"
	"time"
)

// Kind es el tipo de frecuencia. En Go, un tipo basado en string con
// constantes es la forma idiomática de hacer un "enum".
type Kind string

const (
	// Interval: cada N días (lavar ropa cada 3, regar plantas cada 20...).
	Interval Kind = "interval"
	// TimesPerDay: N veces cada día (barrer 2 veces al día).
	TimesPerDay Kind = "times_per_day"
	// Windows: una vez dentro de cada "ventana" de días de la semana.
	// Ej. lavaderos: [[sáb, dom]]. Basura: [[lun..vie], [sáb, dom]].
	Windows Kind = "windows"
	// OnDemand: sin calendario ("algo se ve sucio"); solo suma puntos.
	OnDemand Kind = "on_demand"
)

// Schedule es la regla de una tarea. Solo se usan los campos de su Kind.
//
// Las etiquetas `json:"..."` dicen cómo se llama cada campo en el JSON de la API.
// time.Weekday es un int (0 = domingo), así que en JSON queda como número.
type Schedule struct {
	Kind        Kind             `json:"kind"`
	EveryDays   int              `json:"every_days,omitempty"`    // Interval
	GraceDays   int              `json:"grace_days,omitempty"`    // Interval: tolerancia antes de "atrasada" (ropa: 3 + 1)
	TimesPerDay int              `json:"times_per_day,omitempty"` // TimesPerDay
	Windows     [][]time.Weekday `json:"windows,omitempty"`       // Windows
}

// State es el estado calculado de una tarea para hoy.
type State string

const (
	Due      State = "due"       // toca hoy
	Overdue  State = "overdue"   // ya se pasó
	Done     State = "done"      // hecha en el periodo actual
	Upcoming State = "upcoming"  // todavía no toca
	Optional State = "on_demand" // sin calendario
)

// Status es lo que la app muestra.
type Status struct {
	State State `json:"state"`
	// DueIn: días que faltan para que toque (negativo = días de atraso).
	DueIn int `json:"due_in"`
	// Count/Needed: progreso en el periodo (barrer: 1 de 2 hoy).
	Count  int `json:"count"`
	Needed int `json:"needed"`
}

// Evaluate calcula el estado. completions son las veces que se hizo, created
// cuándo se creó la actividad (puede ir vacío) y now es "ahora"; todo ya en la
// zona horaria de la casa.
func Evaluate(s Schedule, completions []time.Time, created, now time.Time) Status {
	today := civil(now)

	switch s.Kind {
	case Interval:
		return evalInterval(s, completions, created, today)
	case TimesPerDay:
		n := 0
		for _, c := range completions {
			if civil(c).Equal(today) {
				n++
			}
		}
		st := Status{State: Due, Count: n, Needed: s.TimesPerDay}
		if n >= s.TimesPerDay {
			st.State = Done
		}
		return st
	case Windows:
		return evalWindows(s, completions, today)
	default:
		return Status{State: Optional}
	}
}

func evalInterval(s Schedule, completions []time.Time, created, today time.Time) Status {
	if len(completions) == 0 {
		// Nunca se ha hecho: toca ya, y se atrasa (y penaliza, ver Missed)
		// cuando pasa un periodo completo desde que se creó.
		if !created.IsZero() {
			if dueIn := s.EveryDays - days(civil(created), today); dueIn < -s.GraceDays {
				return Status{State: Overdue, DueIn: dueIn, Needed: 1}
			}
		}
		return Status{State: Due, Needed: 1}
	}
	last := civil(slices.MaxFunc(completions, func(a, b time.Time) int { return a.Compare(b) }))
	dueIn := s.EveryDays - days(last, today)

	st := Status{DueIn: dueIn, Needed: 1}
	switch {
	case last.Equal(today):
		st.State, st.Count = Done, 1
	case dueIn > 0:
		st.State = Upcoming
	case dueIn >= -s.GraceDays:
		st.State = Due
	default:
		st.State = Overdue
	}
	return st
}

func evalWindows(s Schedule, completions []time.Time, today time.Time) Status {
	monday := today.AddDate(0, 0, -mondayIndex(today.Weekday()))

	for _, w := range s.Windows {
		if !slices.Contains(w, today.Weekday()) {
			continue
		}
		// Estamos dentro de esta ventana: ¿se hizo en algún día de ella esta semana?
		for _, c := range completions {
			d := civil(c)
			if !d.Before(monday) && !d.After(today) && slices.Contains(w, d.Weekday()) {
				return Status{State: Done, Count: 1, Needed: 1}
			}
		}
		return Status{State: Due, Needed: 1}
	}

	// Hoy no cae en ninguna ventana: ¿cuántos días faltan para la próxima?
	for i := 1; i <= 7; i++ {
		wd := today.AddDate(0, 0, i).Weekday()
		for _, w := range s.Windows {
			if slices.Contains(w, wd) {
				return Status{State: Upcoming, DueIn: i, Needed: 1}
			}
		}
	}
	return Status{State: Optional}
}

// civil quita la hora y deja solo la fecha (en UTC, para restar sin
// problemas de horario de verano).
func civil(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func days(from, to time.Time) int { return int(to.Sub(from).Hours() / 24) }

// mondayIndex: lunes=0 ... domingo=6 (en Go, time.Sunday vale 0).
func mondayIndex(wd time.Weekday) int { return (int(wd) + 6) % 7 }
