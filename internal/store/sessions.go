package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

// SessionTTL es cuánto dura una sesión sin usarse. Cada uso la renueva
// (ver UserBySession), así que en el celular de uso diario no caduca.
const SessionTTL = 90 * 24 * time.Hour

// Credentials devuelve el usuario y el hash de su contraseña, para el login.
func (s *Store) Credentials(ctx context.Context, email string) (User, string, error) {
	var u User
	var hash string
	err := s.db.QueryRow(ctx,
		`SELECT id, household_id, name, email, password_hash FROM users WHERE email = lower($1)`, email,
	).Scan(&u.ID, &u.HouseholdID, &u.Name, &u.Email, &hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, "", ErrNotFound
	}
	return u, hash, err
}

// PasswordHash devuelve el hash de la contraseña de un usuario.
func (s *Store) PasswordHash(ctx context.Context, userID int64) (string, error) {
	var hash string
	err := s.db.QueryRow(ctx, `SELECT password_hash FROM users WHERE id = $1`, userID).Scan(&hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	return hash, err
}

// SetPassword cambia la contraseña y cierra las demás sesiones del usuario
// (todas menos keep, la del dispositivo desde donde se cambió; nil = todas).
func (s *Store) SetPassword(ctx context.Context, userID int64, hash string, keep []byte) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	tag, err := tx.Exec(ctx, `UPDATE users SET password_hash = $2 WHERE id = $1`, userID, hash)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	if _, err := tx.Exec(ctx,
		`DELETE FROM sessions WHERE user_id = $1 AND ($2::bytea IS NULL OR token_hash <> $2)`, userID, keep,
	); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// CreateSession guarda una sesión nueva. De paso borra las caducadas,
// para que la tabla no crezca sin límite.
func (s *Store) CreateSession(ctx context.Context, userID int64, tokenHash []byte) error {
	if _, err := s.db.Exec(ctx, `DELETE FROM sessions WHERE expires_at < $1`, s.Now()); err != nil {
		return err
	}
	_, err := s.db.Exec(ctx,
		`INSERT INTO sessions (token_hash, user_id, expires_at) VALUES ($1, $2, $3)`,
		tokenHash, userID, s.Now().Add(SessionTTL),
	)
	return err
}

// UserBySession devuelve el dueño de una sesión vigente. Si a la sesión le
// queda menos de la mitad de su vida, la renueva (como mucho una escritura
// cada 45 días por dispositivo).
func (s *Store) UserBySession(ctx context.Context, tokenHash []byte) (User, error) {
	var u User
	var expires time.Time
	err := s.db.QueryRow(ctx, `
		SELECT u.id, u.household_id, u.name, u.email, se.expires_at
		FROM sessions se JOIN users u ON u.id = se.user_id
		WHERE se.token_hash = $1 AND se.expires_at > $2`, tokenHash, s.Now(),
	).Scan(&u.ID, &u.HouseholdID, &u.Name, &u.Email, &expires)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrNotFound
	}
	if err != nil {
		return User{}, err
	}
	if expires.Sub(s.Now()) < SessionTTL/2 {
		_, err = s.db.Exec(ctx, `UPDATE sessions SET expires_at = $2 WHERE token_hash = $1`,
			tokenHash, s.Now().Add(SessionTTL))
	}
	return u, err
}

// DeleteSession cierra una sesión (logout). No falla si ya no existía.
func (s *Store) DeleteSession(ctx context.Context, tokenHash []byte) error {
	_, err := s.db.Exec(ctx, `DELETE FROM sessions WHERE token_hash = $1`, tokenHash)
	return err
}
