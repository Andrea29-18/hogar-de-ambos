package store

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
)

// Resultado de una persona en un mes.
const (
	Won  = "won"
	Lost = "lost"
	Tied = "tied"
)

// Score son los puntos de una persona en un mes.
type Score struct {
	User      Person  `json:"user"`
	Earned    int     `json:"earned"`    // por actividades hechas
	Penalties int     `json:"penalties"` // por atrasos (se restan)
	Total     int     `json:"total"`
	Prize     *string `json:"prize"`  // lo que eligió ganar ese mes; null si nada
	Result    string  `json:"result"` // won, lost o tied (en el mes en curso: cómo va)
}

// Scoreboard es el marcador de un mes.
type Scoreboard struct {
	Month  string  `json:"month"`  // "2026-12"
	Closed bool    `json:"closed"` // false = mes en curso
	Scores []Score `json:"scores"` // de mayor a menor
}

// Record es el resumen de una persona en un año (para el "wrapped").
type Record struct {
	User   Person `json:"user"`
	Won    int    `json:"won"`
	Lost   int    `json:"lost"`
	Tied   int    `json:"tied"`
	Points int    `json:"points"` // suma de los totales del año
}

// History son los meses cerrados de un año.
type History struct {
	Year    int          `json:"year"`
	Records []Record     `json:"records"`
	Months  []Scoreboard `json:"months"` // del más reciente al más antiguo
}

func firstOfMonth(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)
}

// Scoreboard calcula el marcador del mes (month = cualquier día; vacío = el actual).
func (s *Store) Scoreboard(ctx context.Context, hh int64, month time.Time) (Scoreboard, error) {
	if month.IsZero() {
		month = s.now()
	}
	first := firstOfMonth(month)
	next := first.AddDate(0, 1, 0)

	rows, err := s.db.Query(ctx, `
		SELECT u.id, u.name,
		       (SELECT COALESCE(sum(c.points), 0) FROM completions c
		        WHERE c.user_id = u.id AND c.done_at >= $2 AND c.done_at < $3),
		       (SELECT COALESCE(sum(p.points), 0) FROM penalties p
		        WHERE p.user_id = u.id AND p.day >= $4 AND p.day < $5),
		       pr.description
		FROM users u
		LEFT JOIN prizes pr ON pr.user_id = u.id AND pr.month = $4
		WHERE u.household_id = $1
		ORDER BY u.id`,
		hh, s.dayStart(first), s.dayStart(next), first, next)
	if err != nil {
		return Scoreboard{}, err
	}
	scores, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Score, error) {
		var sc Score
		err := row.Scan(&sc.User.ID, &sc.User.Name, &sc.Earned, &sc.Penalties, &sc.Prize)
		sc.Total = sc.Earned - sc.Penalties
		return sc, err
	})
	if err != nil {
		return Scoreboard{}, err
	}
	rank(scores)
	return Scoreboard{
		Month:  first.Format("2006-01"),
		Closed: !next.After(s.today()),
		Scores: scores,
	}, nil
}

// rank ordena de mayor a menor y pone el resultado: gana quien tiene más; si
// varias personas empatan arriba, empatan; las demás pierden.
func rank(scores []Score) {
	if len(scores) == 0 {
		return
	}
	slices.SortStableFunc(scores, func(a, b Score) int { return cmp.Compare(b.Total, a.Total) })
	top, n := scores[0].Total, 0
	for _, sc := range scores {
		if sc.Total == top {
			n++
		}
	}
	for i := range scores {
		switch {
		case scores[i].Total < top:
			scores[i].Result = Lost
		case n > 1:
			scores[i].Result = Tied
		default:
			scores[i].Result = Won
		}
	}
}

// History arma el resumen del año (0 = el actual) con los meses ya cerrados,
// desde que existe el hogar.
func (s *Store) History(ctx context.Context, hh int64, year int) (History, error) {
	if year == 0 {
		year = s.now().Year()
	}
	var created time.Time
	if err := s.db.QueryRow(ctx,
		`SELECT created_at FROM households WHERE id = $1`, hh).Scan(&created); err != nil {
		return History{}, err
	}
	h := History{Year: year, Records: []Record{}, Months: []Scoreboard{}}
	from := time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC)
	if c := firstOfMonth(created.In(s.loc)); c.After(from) {
		from = c
	}
	until := firstOfMonth(s.now()) // el mes en curso no cuenta
	if end := time.Date(year+1, 1, 1, 0, 0, 0, 0, time.UTC); end.Before(until) {
		until = end
	}

	byUser := map[int64]int{} // id → posición en Records
	for m := from; m.Before(until); m = m.AddDate(0, 1, 0) {
		sb, err := s.Scoreboard(ctx, hh, m)
		if err != nil {
			return History{}, err
		}
		h.Months = append([]Scoreboard{sb}, h.Months...)
		for _, sc := range sb.Scores {
			i, ok := byUser[sc.User.ID]
			if !ok {
				i = len(h.Records)
				byUser[sc.User.ID] = i
				h.Records = append(h.Records, Record{User: sc.User})
			}
			r := &h.Records[i]
			r.Points += sc.Total
			switch sc.Result {
			case Won:
				r.Won++
			case Lost:
				r.Lost++
			case Tied:
				r.Tied++
			}
		}
	}
	return h, nil
}

// SetPrize guarda (o borra, si viene vacío) el premio que userID quiere si
// gana ese mes. Solo se puede elegir para el mes en curso o el siguiente.
func (s *Store) SetPrize(ctx context.Context, userID int64, month time.Time, description string) error {
	if month.IsZero() {
		month = s.now()
	}
	first := firstOfMonth(month)
	current := firstOfMonth(s.now())
	if first.Before(current) || first.After(current.AddDate(0, 1, 0)) {
		return invalid("el premio solo se puede elegir para este mes o el siguiente")
	}
	description = strings.TrimSpace(description)
	if utf8.RuneCountInString(description) > 200 {
		return invalid("el premio puede tener hasta 200 caracteres")
	}
	if description == "" {
		_, err := s.db.Exec(ctx, `DELETE FROM prizes WHERE user_id = $1 AND month = $2`, userID, first)
		return err
	}
	_, err := s.db.Exec(ctx, `
		INSERT INTO prizes (user_id, month, description) VALUES ($1, $2, $3)
		ON CONFLICT (user_id, month) DO UPDATE SET description = EXCLUDED.description`,
		userID, first, description)
	return err
}
