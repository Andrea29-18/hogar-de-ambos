package schedule

import (
	"slices"
	"time"
)

// Missed devuelve los días en que venció un periodo de la actividad sin que
// nadie la hiciera, entre from y to (inclusive). Es la base de las
// penalizaciones: una por cada día devuelto.
//
//   - Interval: vence `every_days` después de la última vez (o de su creación,
//     si nunca se ha hecho), y otra vez cada `every_days` mientras siga sin
//     hacerse. No hay tolerancia: para eso están los recordatorios.
//   - TimesPerDay: cada día en que no se completaron las veces pedidas.
//   - Windows: el último día de cada ventana en que no se hizo.
//   - OnDemand: nunca.
//
// completions deben venir en la zona horaria de la casa e incluir, además de
// las de [from, to], la última anterior a from y las de la semana de from.
func Missed(s Schedule, completions []time.Time, created, from, to time.Time) []time.Time {
	from, to = civil(from), civil(to)
	if to.Before(from) {
		return nil
	}
	done := make([]time.Time, len(completions))
	for i, c := range completions {
		done[i] = civil(c)
	}
	slices.SortFunc(done, func(a, b time.Time) int { return a.Compare(b) })

	var out []time.Time
	switch s.Kind {
	case Interval:
		out = missedInterval(s, done, civil(created), from, to)
	case TimesPerDay:
		for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
			if countOn(done, d) < s.TimesPerDay {
				out = append(out, d)
			}
		}
	case Windows:
		for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
			if w, ok := endsWindow(s.Windows, d); ok && !doneInWindow(done, w, d) {
				out = append(out, d)
			}
		}
	}
	return out
}

// IsDaily: las actividades diarias penalizan el doble.
func (s Schedule) IsDaily() bool {
	return s.Kind == TimesPerDay || (s.Kind == Interval && s.EveryDays == 1)
}

func missedInterval(s Schedule, done []time.Time, base, from, to time.Time) []time.Time {
	var out []time.Time
	// add agrega los vencimientos contados desde base que caen antes de until.
	add := func(until time.Time) {
		d := base.AddDate(0, 0, s.EveryDays)
		if d.Before(from) { // salta de golpe los periodos ya revisados
			k := (days(d, from) + s.EveryDays - 1) / s.EveryDays
			d = d.AddDate(0, 0, k*s.EveryDays)
		}
		for ; d.Before(until) && !d.After(to); d = d.AddDate(0, 0, s.EveryDays) {
			out = append(out, d)
		}
	}
	for _, c := range done {
		if c.After(to) {
			break
		}
		if c.Before(base) {
			continue
		}
		add(c) // hacerla el mismo día del vencimiento llega a tiempo
		base = c
	}
	add(to.AddDate(0, 0, 1))
	return out
}

func countOn(done []time.Time, d time.Time) int {
	n := 0
	for _, c := range done {
		if c.Equal(d) {
			n++
		}
	}
	return n
}

// endsWindow dice si d es el último día (de lunes a domingo) de alguna ventana.
func endsWindow(ws [][]time.Weekday, d time.Time) ([]time.Weekday, bool) {
	for _, w := range ws {
		last := slices.MaxFunc(w, func(a, b time.Weekday) int { return mondayIndex(a) - mondayIndex(b) })
		if last == d.Weekday() {
			return w, true
		}
	}
	return nil, false
}

// doneInWindow: ¿se hizo en algún día de la ventana w de la semana que termina en end?
func doneInWindow(done []time.Time, w []time.Weekday, end time.Time) bool {
	monday := end.AddDate(0, 0, -mondayIndex(end.Weekday()))
	for _, c := range done {
		if !c.Before(monday) && !c.After(end) && slices.Contains(w, c.Weekday()) {
			return true
		}
	}
	return false
}
