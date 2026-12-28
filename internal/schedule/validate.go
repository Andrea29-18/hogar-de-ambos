package schedule

import (
	"errors"
	"fmt"
	"time"
)

// Validate revisa que la regla tenga sentido antes de guardarla.
// errors.New / fmt.Errorf: en Go los errores son valores normales, no excepciones.
func (s Schedule) Validate() error {
	switch s.Kind {
	case Interval:
		if s.EveryDays < 1 || s.EveryDays > 365 {
			return errors.New("every_days debe estar entre 1 y 365")
		}
		if s.GraceDays < 0 || s.GraceDays > s.EveryDays {
			return errors.New("grace_days debe estar entre 0 y every_days")
		}
	case TimesPerDay:
		if s.TimesPerDay < 1 || s.TimesPerDay > 10 {
			return errors.New("times_per_day debe estar entre 1 y 10")
		}
	case Windows:
		if len(s.Windows) == 0 || len(s.Windows) > 7 {
			return errors.New("windows debe tener entre 1 y 7 ventanas")
		}
		seen := map[time.Weekday]bool{}
		for i, w := range s.Windows {
			if len(w) == 0 {
				return fmt.Errorf("la ventana %d está vacía", i+1)
			}
			for _, d := range w {
				if d < time.Sunday || d > time.Saturday {
					return fmt.Errorf("día %d inválido (0 = domingo ... 6 = sábado)", d)
				}
				if seen[d] {
					return fmt.Errorf("el día %d aparece en dos ventanas", d)
				}
				seen[d] = true
			}
		}
	case OnDemand:
		// sin datos extra
	default:
		return fmt.Errorf("tipo de frecuencia desconocido %q", s.Kind)
	}
	return nil
}
