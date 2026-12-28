package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"casa/internal/schedule"
)

// Penalty es una penalización: puntos que se restan por una actividad atrasada.
type Penalty struct {
	ID       int64  `json:"id"`
	TaskID   int64  `json:"task_id"`
	TaskName string `json:"task_name"`
	User     Person `json:"user"`
	Day      string `json:"day"` // "2026-12-21": el día en que venció sin hacerse
	Points   int    `json:"points"`
}

// pendingTask: lo que hace falta de una actividad para revisar sus atrasos.
type pendingTask struct {
	id         int64
	points     int
	sched      schedule.Schedule
	assignedTo *int64
	claimedBy  *int64
	claimedAt  *time.Time
	created    time.Time
	checked    time.Time // penalized_until
}

// ApplyPenalties revisa los días ya terminados (hasta ayer) de cada actividad
// activa y registra una penalización por cada periodo que venció sin hacerse.
// Se puede llamar las veces que sea: lo ya revisado no se vuelve a cobrar, y
// cuando todo está al día es una sola consulta. Por eso se llama antes de
// mostrar actividades o puntos (y la podrá llamar el cron de los avisos).
func (s *Store) ApplyPenalties(ctx context.Context, hh int64) error {
	yesterday := s.today().AddDate(0, 0, -1)

	var pending bool
	if err := s.db.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM tasks
		               WHERE household_id = $1 AND NOT disabled AND penalized_until < $2)`,
		hh, yesterday).Scan(&pending); err != nil || !pending {
		return err
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// Candado por hogar: si dos peticiones llegan a la vez, la segunda espera
	// y luego ya no encuentra nada pendiente.
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, hh); err != nil {
		return err
	}

	tasks, err := s.pendingTasks(ctx, tx, hh, yesterday)
	if err != nil || len(tasks) == 0 {
		return err
	}
	rows, err := tx.Query(ctx, `SELECT id FROM users WHERE household_id = $1 ORDER BY id`, hh)
	if err != nil {
		return err
	}
	everyone, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		return err
	}
	done, err := s.recentCompletions(ctx, tx, tasks)
	if err != nil {
		return err
	}

	ids := make([]int64, len(tasks))
	for i, t := range tasks {
		ids[i] = t.id
		from := t.checked.AddDate(0, 0, 1)
		for _, day := range schedule.Missed(t.sched, done[t.id], t.created.In(s.loc), from, yesterday) {
			points := t.points
			if t.sched.IsDaily() {
				points *= 2
			}
			for _, uid := range s.responsible(t, done[t.id], day, everyone) {
				if _, err := tx.Exec(ctx, `
					INSERT INTO penalties (task_id, user_id, day, points) VALUES ($1, $2, $3, $4)
					ON CONFLICT DO NOTHING`, t.id, uid, day, points); err != nil {
					return err
				}
			}
		}
	}
	if _, err := tx.Exec(ctx,
		`UPDATE tasks SET penalized_until = $2 WHERE id = ANY($1)`, ids, yesterday); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *Store) pendingTasks(ctx context.Context, q querier, hh int64, until time.Time) ([]pendingTask, error) {
	rows, err := q.Query(ctx, `
		SELECT id, points, schedule_kind, COALESCE(every_days, 0), grace_days,
		       COALESCE(times_per_day, 0), windows, assigned_to, claimed_by, claimed_at,
		       created_at, penalized_until
		FROM tasks
		WHERE household_id = $1 AND NOT disabled AND penalized_until < $2`, hh, until)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (pendingTask, error) {
		var (
			t       pendingTask
			kind    string
			windows []byte
		)
		err := row.Scan(&t.id, &t.points, &kind, &t.sched.EveryDays, &t.sched.GraceDays,
			&t.sched.TimesPerDay, &windows, &t.assignedTo, &t.claimedBy, &t.claimedAt,
			&t.created, &t.checked)
		if err != nil {
			return t, err
		}
		return t, parseSchedule(&t.sched, kind, windows)
	})
}

// recentCompletions trae, por actividad, las realizaciones desde una semana
// antes del primer día por revisar (las ventanas miran la semana completa)
// más la última anterior (de ella cuentan los periodos de "cada N días").
func (s *Store) recentCompletions(ctx context.Context, q querier, tasks []pendingTask) (map[int64][]time.Time, error) {
	ids := make([]int64, len(tasks))
	first := tasks[0].checked
	for i, t := range tasks {
		ids[i] = t.id
		if t.checked.Before(first) {
			first = t.checked
		}
	}
	since := s.dayStart(first.AddDate(0, 0, -6))

	rows, err := q.Query(ctx, `
		SELECT task_id, done_at FROM completions WHERE task_id = ANY($1) AND done_at >= $2
		UNION ALL
		(SELECT DISTINCT ON (task_id) task_id, done_at FROM completions
		 WHERE task_id = ANY($1) AND done_at < $2
		 ORDER BY task_id, done_at DESC)`, ids, since)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := map[int64][]time.Time{}
	for rows.Next() {
		var (
			id int64
			at time.Time
		)
		if err := rows.Scan(&id, &at); err != nil {
			return nil, err
		}
		out[id] = append(out[id], at.In(s.loc))
	}
	return out, rows.Err()
}

// responsible decide a quién se le resta por el periodo que venció el día
// day: a la persona asignada; si no, a quien la tenía tomada al terminar ese
// día; si nadie, a todas.
func (s *Store) responsible(t pendingTask, done []time.Time, day time.Time, everyone []int64) []int64 {
	if t.assignedTo != nil {
		return []int64{*t.assignedTo}
	}
	end := s.dayStart(day.AddDate(0, 0, 1))
	if t.claimedBy != nil && t.claimedAt != nil && t.claimedAt.Before(end) {
		active := true // la toma termina en cuanto alguien la hace
		for _, c := range done {
			if !c.Before(*t.claimedAt) && c.Before(end) {
				active = false
				break
			}
		}
		if active {
			return []int64{*t.claimedBy}
		}
	}
	return everyone
}

// Penalties lista las penalizaciones del mes (month = cualquier día del mes;
// vacío = el mes actual).
func (s *Store) Penalties(ctx context.Context, hh int64, month time.Time) ([]Penalty, error) {
	if month.IsZero() {
		month = s.now()
	}
	first := time.Date(month.Year(), month.Month(), 1, 0, 0, 0, 0, time.UTC)
	rows, err := s.db.Query(ctx, `
		SELECT p.id, t.id, t.name, u.id, u.name, to_char(p.day, 'YYYY-MM-DD'), p.points
		FROM penalties p
		JOIN tasks t ON t.id = p.task_id
		JOIN users u ON u.id = p.user_id
		WHERE t.household_id = $1 AND p.day >= $2 AND p.day < $3
		ORDER BY p.day DESC, t.name, u.name`, hh, first, first.AddDate(0, 1, 0))
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Penalty, error) {
		var p Penalty
		err := row.Scan(&p.ID, &p.TaskID, &p.TaskName, &p.User.ID, &p.User.Name, &p.Day, &p.Points)
		return p, err
	})
}
