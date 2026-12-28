// Package store es el único lugar que habla SQL. Los handlers HTTP le piden
// cosas ("lista las tareas del hogar 3") sin saber cómo se guardan.
package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Errores "centinela": el handler los compara con errors.Is para elegir
// el código HTTP (404, 409...).
var (
	ErrNotFound    = errors.New("no encontrado")
	ErrAlreadyDone = errors.New("esta actividad ya está hecha en este periodo")
	ErrAssigned    = errors.New("esta actividad está asignada; no se puede tomar")
	ErrClaimed     = errors.New("esta actividad ya la tomó otra persona")
)

// ValidationError: datos inválidos que mandó el usuario (→ HTTP 400).
type ValidationError struct{ Msg string }

func (e ValidationError) Error() string { return e.Msg }

func invalid(format string, a ...any) error {
	return ValidationError{Msg: fmt.Sprintf(format, a...)}
}

// querier lo cumplen tanto el pool como una transacción (pgx.Tx).
// En Go las interfaces se cumplen solas: basta con tener los métodos,
// no hay que declarar "implements". Así la misma función sirve dentro
// y fuera de una transacción.
type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

type Store struct {
	db  *pgxpool.Pool
	loc *time.Location
	// Now se puede reemplazar en pruebas para fijar "hoy".
	Now func() time.Time
}

func New(db *pgxpool.Pool, loc *time.Location) *Store {
	return &Store{db: db, loc: loc, Now: time.Now}
}

// now es "ahora" en la zona horaria de la casa.
func (s *Store) now() time.Time { return s.Now().In(s.loc) }

// today es la fecha de hoy en la casa, sin hora (en UTC, como las columnas DATE).
func (s *Store) today() time.Time { return civilDay(s.now()) }

func civilDay(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// dayStart es la medianoche de esa fecha en la zona de la casa.
func (s *Store) dayStart(day time.Time) time.Time {
	y, m, d := day.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, s.loc)
}

func startOfDay(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, t.Location())
}
