package store

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"casa/internal/seed"
)

type User struct {
	ID          int64  `json:"id"`
	HouseholdID int64  `json:"household_id"`
	Name        string `json:"name"`
	Email       string `json:"email"`
}

type NewUser struct {
	Name, Email, PasswordHash string
}

// Household son los datos y ajustes que comparte todo el hogar.
type Household struct {
	Name string `json:"name"`
	// ShowScoreboard: si se ve el marcador. Puntero porque hay tres casos:
	// sí, no y "todavía no lo deciden" (null).
	ShowScoreboard *bool    `json:"show_scoreboard"`
	Members        []Person `json:"members"`
}

func (s *Store) Household(ctx context.Context, hh int64) (Household, error) {
	var h Household
	err := s.db.QueryRow(ctx, `SELECT name, show_scoreboard FROM households WHERE id = $1`, hh).
		Scan(&h.Name, &h.ShowScoreboard)
	if errors.Is(err, pgx.ErrNoRows) {
		return Household{}, ErrNotFound
	}
	if err != nil {
		return Household{}, err
	}
	rows, err := s.db.Query(ctx, `SELECT id, name FROM users WHERE household_id = $1 ORDER BY id`, hh)
	if err != nil {
		return Household{}, err
	}
	h.Members, err = pgx.CollectRows(rows, pgx.RowToStructByPos[Person])
	return h, err
}

func (s *Store) SetShowScoreboard(ctx context.Context, hh int64, show bool) (Household, error) {
	tag, err := s.db.Exec(ctx, `UPDATE households SET show_scoreboard = $2 WHERE id = $1`, hh, show)
	if err := affected(tag.RowsAffected(), err); err != nil {
		return Household{}, err
	}
	return s.Household(ctx, hh)
}

// CreateHousehold crea el hogar, sus personas y las tareas iniciales,
// todo en una transacción: si algo falla, no queda nada a medias.
func (s *Store) CreateHousehold(ctx context.Context, name string, members []NewUser) ([]User, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var hh int64
	if err := tx.QueryRow(ctx, `INSERT INTO households (name) VALUES ($1) RETURNING id`, name).Scan(&hh); err != nil {
		return nil, err
	}

	users := make([]User, 0, len(members))
	for _, m := range members {
		u := User{HouseholdID: hh, Name: m.Name, Email: strings.ToLower(m.Email)}
		err := tx.QueryRow(ctx,
			`INSERT INTO users (household_id, name, email, password_hash) VALUES ($1, $2, $3, $4) RETURNING id`,
			hh, u.Name, u.Email, m.PasswordHash,
		).Scan(&u.ID)
		if err != nil {
			return nil, fmt.Errorf("crear usuario %s: %w", m.Email, err)
		}
		users = append(users, u)
	}

	for _, t := range seed.Tasks {
		in := TaskInput{Name: t.Name, Instructions: t.Instructions, Points: t.Points, Schedule: t.Schedule}
		if !t.PerUser {
			if _, err := s.insertTask(ctx, tx, hh, in); err != nil {
				return nil, fmt.Errorf("tarea %q: %w", t.Name, err)
			}
			continue
		}
		// Una copia por persona, asignada a ella ("Limpiar cuarto de Ana").
		for _, u := range users {
			mine := in // copia del struct (en Go asignar un struct copia sus valores)
			mine.Name = t.Name + " de " + u.Name
			mine.AssignedTo = &u.ID
			if _, err := s.insertTask(ctx, tx, hh, mine); err != nil {
				return nil, fmt.Errorf("tarea %q: %w", mine.Name, err)
			}
		}
	}
	if err := seedPlaces(ctx, tx, hh); err != nil {
		return nil, fmt.Errorf("lugares de la despensa: %w", err)
	}
	return users, tx.Commit(ctx)
}

func (s *Store) UserByEmail(ctx context.Context, email string) (User, error) {
	var u User
	err := s.db.QueryRow(ctx,
		`SELECT id, household_id, name, email FROM users WHERE email = lower($1)`, email,
	).Scan(&u.ID, &u.HouseholdID, &u.Name, &u.Email)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrNotFound
	}
	return u, err
}
