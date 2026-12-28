package store

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"casa/internal/schedule"
)

type Person struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type LastDone struct {
	At time.Time `json:"at"`
	By string    `json:"by"`
}

// Task es una tarea tal como la ve la app: con su estado de hoy ya calculado.
type Task struct {
	ID           int64             `json:"id"`
	Name         string            `json:"name"`
	Instructions string            `json:"instructions"`
	Points       int               `json:"points"`
	Schedule     schedule.Schedule `json:"schedule"`
	AssignedTo   *Person           `json:"assigned_to"` // puntero: puede ser null
	ClaimedBy    *Person           `json:"claimed_by"`  // quien la tomó y aún no la hace
	Enabled      bool              `json:"enabled"`
	Status       schedule.Status   `json:"status"`
	LastDone     *LastDone         `json:"last_done"`

	claimedAt time.Time // sin exportar: no salen en el JSON
	createdAt time.Time
}

// TaskInput es lo que se recibe al crear o editar una tarea.
type TaskInput struct {
	Name         string            `json:"name"`
	Instructions string            `json:"instructions"`
	Points       int               `json:"points"`
	Schedule     schedule.Schedule `json:"schedule"`
	AssignedTo   *int64            `json:"assigned_to"`
}

// normalize limpia espacios y valida. Recibe un puntero (*TaskInput)
// porque modifica el struct original.
func (in *TaskInput) normalize() error {
	in.Name = strings.TrimSpace(in.Name)
	in.Instructions = strings.TrimSpace(in.Instructions)
	switch {
	case in.Name == "" || utf8.RuneCountInString(in.Name) > 80:
		return invalid("el nombre debe tener entre 1 y 80 caracteres")
	case utf8.RuneCountInString(in.Instructions) > 2000:
		return invalid("las instrucciones pueden tener hasta 2000 caracteres")
	case in.Points < 1 || in.Points > 10:
		return invalid("los puntos van de 1 a 10")
	}
	if err := in.Schedule.Validate(); err != nil {
		return invalid("frecuencia: %v", err)
	}
	return nil
}

// ── Lectura ───────────────────────────────────────────────────────────

// ListTasks devuelve las tareas activas, o con disabled=true las deshabilitadas
// (para poder volver a activarlas).
func (s *Store) ListTasks(ctx context.Context, hh int64, disabled bool) ([]Task, error) {
	return s.loadTasks(ctx, s.db, hh, nil, &disabled)
}

// GetTask devuelve la tarea esté activa o no.
func (s *Store) GetTask(ctx context.Context, hh, id int64) (Task, error) {
	ts, err := s.loadTasks(ctx, s.db, hh, &id, nil)
	if err != nil {
		return Task{}, err
	}
	if len(ts) == 0 {
		return Task{}, ErrNotFound
	}
	return ts[0], nil
}

// loadTasks lee las tareas y calcula su estado. Filtros opcionales (nil = sin
// filtro): only = solo esa tarea; disabled = solo activas o solo deshabilitadas.
func (s *Store) loadTasks(ctx context.Context, q querier, hh int64, only *int64, disabled *bool) ([]Task, error) {
	rows, err := q.Query(ctx, `
		SELECT t.id, t.name, t.instructions, t.points, t.schedule_kind,
		       COALESCE(t.every_days, 0), t.grace_days, COALESCE(t.times_per_day, 0), t.windows,
		       u.id, u.name, NOT t.disabled, c.id, c.name, t.claimed_at, t.created_at
		FROM tasks t
		LEFT JOIN users u ON u.id = t.assigned_to
		LEFT JOIN users c ON c.id = t.claimed_by
		WHERE t.household_id = $1
		  AND ($2::bigint IS NULL OR t.id = $2)
		  AND ($3::boolean IS NULL OR t.disabled = $3)`, hh, only, disabled)
	if err != nil {
		return nil, err
	}
	tasks, err := pgx.CollectRows(rows, scanTask)
	if err != nil || len(tasks) == 0 {
		return tasks, err
	}

	hist, err := s.history(ctx, q, hh, only)
	if err != nil {
		return nil, err
	}

	now := s.now()
	for i := range tasks {
		t := &tasks[i] // puntero al elemento para modificarlo en el slice
		var times []time.Time
		if h := hist[t.ID]; h != nil {
			times, t.LastDone = h.times, h.last
		}
		t.Status = schedule.Evaluate(t.Schedule, times, t.createdAt.In(s.loc), now)
		// El claim deja de contar en cuanto alguien hace la actividad.
		if t.ClaimedBy != nil && t.LastDone != nil && !t.LastDone.At.Before(t.claimedAt) {
			t.ClaimedBy = nil
		}
	}
	sortTasks(tasks)
	return tasks, nil
}

func scanTask(row pgx.CollectableRow) (Task, error) {
	var (
		t       Task
		kind    string
		windows []byte
		uid     *int64 // LEFT JOIN: puede venir NULL
		uname   *string
		cid     *int64
		cname   *string
		cat     *time.Time
	)
	err := row.Scan(&t.ID, &t.Name, &t.Instructions, &t.Points, &kind,
		&t.Schedule.EveryDays, &t.Schedule.GraceDays, &t.Schedule.TimesPerDay, &windows,
		&uid, &uname, &t.Enabled, &cid, &cname, &cat, &t.createdAt)
	if err != nil {
		return t, err
	}
	if err := parseSchedule(&t.Schedule, kind, windows); err != nil {
		return t, err
	}
	if uid != nil {
		t.AssignedTo = &Person{ID: *uid, Name: *uname}
	} else if cid != nil && cat != nil { // una asignada no se puede tomar
		t.ClaimedBy = &Person{ID: *cid, Name: *cname}
		t.claimedAt = *cat
	}
	return t, nil
}

// parseSchedule completa lo que no se lee directo de las columnas.
func parseSchedule(s *schedule.Schedule, kind string, windows []byte) error {
	s.Kind = schedule.Kind(kind)
	if windows == nil {
		return nil
	}
	return json.Unmarshal(windows, &s.Windows)
}

type history struct {
	times []time.Time
	last  *LastDone
}

// history trae, por tarea, la última vez que se hizo + todo lo de los
// últimos 7 días (lo que necesitan "barrer 2 al día" y las ventanas semanales).
func (s *Store) history(ctx context.Context, q querier, hh int64, only *int64) (map[int64]*history, error) {
	since := startOfDay(s.now()).AddDate(0, 0, -7)
	rows, err := q.Query(ctx, `
		SELECT task_id, done_at, name FROM (
			SELECT c.task_id, c.done_at, u.name,
			       row_number() OVER (PARTITION BY c.task_id ORDER BY c.done_at DESC) AS rn
			FROM completions c
			JOIN tasks t ON t.id = c.task_id
			JOIN users u ON u.id = c.user_id
			WHERE t.household_id = $1 AND ($2::bigint IS NULL OR t.id = $2)
		) x
		WHERE rn = 1 OR done_at >= $3`, hh, only, since)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := map[int64]*history{}
	for rows.Next() {
		var (
			id int64
			at time.Time
			by string
		)
		if err := rows.Scan(&id, &at, &by); err != nil {
			return nil, err
		}
		at = at.In(s.loc)
		h := out[id]
		if h == nil {
			h = &history{}
			out[id] = h
		}
		h.times = append(h.times, at)
		if h.last == nil || at.After(h.last.At) {
			h.last = &LastDone{At: at, By: by}
		}
	}
	return out, rows.Err()
}

// sortTasks: atrasadas, luego las de hoy, hechas, próximas y a demanda.
func sortTasks(ts []Task) {
	rank := map[schedule.State]int{
		schedule.Overdue: 0, schedule.Due: 1, schedule.Done: 2, schedule.Upcoming: 3, schedule.Optional: 4,
	}
	slices.SortFunc(ts, func(a, b Task) int {
		return cmp.Or( // cmp.Or devuelve la primera comparación distinta de 0
			cmp.Compare(rank[a.Status.State], rank[b.Status.State]),
			cmp.Compare(a.Status.DueIn, b.Status.DueIn),
			strings.Compare(a.Name, b.Name),
		)
	})
}

// ── Escritura ─────────────────────────────────────────────────────────

func (s *Store) CreateTask(ctx context.Context, hh int64, in TaskInput) (Task, error) {
	id, err := s.insertTask(ctx, s.db, hh, in)
	if err != nil {
		return Task{}, err
	}
	return s.GetTask(ctx, hh, id)
}

func (s *Store) UpdateTask(ctx context.Context, hh, id int64, in TaskInput) (Task, error) {
	if err := in.normalize(); err != nil {
		return Task{}, err
	}
	if err := checkAssignee(ctx, s.db, hh, in.AssignedTo); err != nil {
		return Task{}, err
	}
	c := columnsOf(in.Schedule)
	tag, err := s.db.Exec(ctx, `
		UPDATE tasks SET name = $3, instructions = $4, points = $5, schedule_kind = $6,
		       every_days = $7, grace_days = $8, times_per_day = $9, windows = $10, assigned_to = $11,
		       -- al asignarla se olvida quién la había tomado
		       claimed_by = CASE WHEN $11::bigint IS NULL THEN claimed_by END,
		       claimed_at = CASE WHEN $11::bigint IS NULL THEN claimed_at END
		WHERE id = $1 AND household_id = $2`, // también se editan las deshabilitadas
		id, hh, in.Name, in.Instructions, in.Points, string(in.Schedule.Kind),
		c.everyDays, c.graceDays, c.timesPerDay, c.windows, in.AssignedTo)
	if err != nil {
		return Task{}, err
	}
	if tag.RowsAffected() == 0 {
		return Task{}, ErrNotFound
	}
	return s.GetTask(ctx, hh, id)
}

// SetTaskEnabled deshabilita o reactiva una tarea. Las tareas nunca se
// borran: así se conservan sus puntos de meses pasados.
func (s *Store) SetTaskEnabled(ctx context.Context, hh, id int64, enabled bool) (Task, error) {
	// Antes de deshabilitarla se cobran los atrasos que ya tenía. Mientras
	// está deshabilitada no penaliza, y el día que se reactiva tampoco.
	if err := s.ApplyPenalties(ctx, hh); err != nil {
		return Task{}, err
	}
	tag, err := s.db.Exec(ctx, `
		UPDATE tasks SET disabled = $3,
		       penalized_until = CASE WHEN $3 THEN penalized_until ELSE GREATEST(penalized_until, $4) END
		WHERE id = $1 AND household_id = $2`, id, hh, !enabled, s.today())
	if err := affected(tag.RowsAffected(), err); err != nil {
		return Task{}, err
	}
	return s.GetTask(ctx, hh, id)
}

// Complete registra que userID hizo la tarea y devuelve el id del registro
// (para poder deshacerlo).
func (s *Store) Complete(ctx context.Context, hh, taskID, userID int64) (int64, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	// FOR UPDATE bloquea la fila: si los dos celulares tocan "Hecho" a la vez,
	// el segundo espera al primero y luego ve que ya está hecha.
	var points int
	err = tx.QueryRow(ctx,
		`SELECT points FROM tasks WHERE id = $1 AND household_id = $2 AND NOT disabled FOR UPDATE`,
		taskID, hh).Scan(&points)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrNotFound
	}
	if err != nil {
		return 0, err
	}

	// Cualquiera puede hacer cualquier tarea, aunque esté asignada a otra
	// persona ("robarla"): los puntos son de quien la hace.
	ts, err := s.loadTasks(ctx, tx, hh, &taskID, nil)
	if err != nil {
		return 0, err
	}
	// Evita sumar puntos de más: barrer 3 veces, lavar ropa 2 veces el mismo día...
	if ts[0].Status.State == schedule.Done {
		return 0, ErrAlreadyDone
	}

	var id int64
	if err := tx.QueryRow(ctx,
		`INSERT INTO completions (task_id, user_id, points) VALUES ($1, $2, $3) RETURNING id`,
		taskID, userID, points).Scan(&id); err != nil {
		return 0, err
	}
	return id, tx.Commit(ctx)
}

// Claim hace que userID "tome" la actividad: se compromete a hacerla y ya no
// la puede soltar. Tomarla otra vez uno mismo no hace nada.
func (s *Store) Claim(ctx context.Context, hh, taskID, userID int64) (Task, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return Task{}, err
	}
	defer tx.Rollback(ctx)

	// Bloquea la fila: si los dos la toman a la vez, gana el primero.
	var one int
	err = tx.QueryRow(ctx,
		`SELECT 1 FROM tasks WHERE id = $1 AND household_id = $2 AND NOT disabled FOR UPDATE`,
		taskID, hh).Scan(&one)
	if errors.Is(err, pgx.ErrNoRows) {
		return Task{}, ErrNotFound
	}
	if err != nil {
		return Task{}, err
	}

	ts, err := s.loadTasks(ctx, tx, hh, &taskID, nil)
	if err != nil {
		return Task{}, err
	}
	t := ts[0]
	switch {
	case t.AssignedTo != nil:
		return Task{}, ErrAssigned
	case t.ClaimedBy != nil && t.ClaimedBy.ID == userID:
		return t, nil
	case t.ClaimedBy != nil:
		return Task{}, ErrClaimed
	case t.Status.State == schedule.Done:
		return Task{}, ErrAlreadyDone
	}

	if _, err := tx.Exec(ctx,
		`UPDATE tasks SET claimed_by = $2, claimed_at = now() WHERE id = $1`, // now() igual que done_at
		taskID, userID); err != nil {
		return Task{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Task{}, err
	}
	return s.GetTask(ctx, hh, taskID)
}

// Undo borra un registro propio de las últimas 24 h ("se me fue el dedo").
// Devuelve el id de la tarea.
func (s *Store) Undo(ctx context.Context, hh, completionID, userID int64) (int64, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	var (
		taskID int64
		doneAt time.Time
	)
	err = tx.QueryRow(ctx, `
		DELETE FROM completions c USING tasks t
		WHERE c.id = $1 AND t.id = c.task_id AND t.household_id = $2
		  AND c.user_id = $3 AND c.done_at > now() - interval '24 hours'
		RETURNING c.task_id, c.done_at`, completionID, hh, userID).Scan(&taskID, &doneAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrNotFound
	}
	if err != nil {
		return 0, err
	}
	// Si ese día ya se había revisado, se revisa otra vez: hacerla a las
	// 23:59 y deshacerla en la mañana no libra de la penalización.
	if _, err := tx.Exec(ctx,
		`UPDATE tasks SET penalized_until = GREATEST(LEAST(penalized_until, $2),
		                                          (created_at AT TIME ZONE $3)::date) -- el día de creación no se cobra
		 WHERE id = $1`,
		taskID, civilDay(doneAt.In(s.loc)).AddDate(0, 0, -1), s.loc.String()); err != nil {
		return 0, err
	}
	return taskID, tx.Commit(ctx)
}

// ── Ayudantes ─────────────────────────────────────────────────────────

func (s *Store) insertTask(ctx context.Context, q querier, hh int64, in TaskInput) (int64, error) {
	if err := in.normalize(); err != nil {
		return 0, err
	}
	if err := checkAssignee(ctx, q, hh, in.AssignedTo); err != nil {
		return 0, err
	}
	c := columnsOf(in.Schedule)
	var id int64
	err := q.QueryRow(ctx, `
		INSERT INTO tasks (household_id, name, instructions, points, schedule_kind,
		                   every_days, grace_days, times_per_day, windows, assigned_to, penalized_until)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11) RETURNING id`,
		hh, in.Name, in.Instructions, in.Points, string(in.Schedule.Kind),
		c.everyDays, c.graceDays, c.timesPerDay, c.windows, in.AssignedTo, s.today()).Scan(&id)
	return id, err
}

func checkAssignee(ctx context.Context, q querier, hh int64, uid *int64) error {
	if uid == nil {
		return nil
	}
	var ok bool
	if err := q.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM users WHERE id = $1 AND household_id = $2)`, *uid, hh,
	).Scan(&ok); err != nil {
		return err
	}
	if !ok {
		return invalid("la persona asignada no es de este hogar")
	}
	return nil
}

// scheduleCols: solo se guardan las columnas del tipo de frecuencia elegido;
// las demás quedan en NULL (un puntero nil se guarda como NULL).
type scheduleCols struct {
	everyDays, timesPerDay *int
	graceDays              int
	windows                any
}

func columnsOf(s schedule.Schedule) scheduleCols {
	var c scheduleCols
	switch s.Kind {
	case schedule.Interval:
		c.everyDays, c.graceDays = &s.EveryDays, s.GraceDays
	case schedule.TimesPerDay:
		c.timesPerDay = &s.TimesPerDay
	case schedule.Windows:
		b, _ := json.Marshal(s.Windows) // [][]Weekday siempre se puede serializar
		c.windows = string(b)
	}
	return c
}
