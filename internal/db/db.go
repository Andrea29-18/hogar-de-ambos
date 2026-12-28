// Package db abre la conexión a Postgres y aplica las migraciones.
package db

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"log/slog"
	"sort"

	"github.com/jackc/pgx/v5/pgxpool"
)

// go:embed mete los .sql dentro del binario: no hay que copiar archivos al servidor.
//
//go:embed migrations/*.sql
var migrations embed.FS

// Open crea un pool de conexiones y verifica que la base responde.
func Open(ctx context.Context, url string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("abrir pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping a la base: %w", err)
	}
	return pool, nil
}

// Migrate aplica, en orden, las migraciones que aún no se han aplicado.
// Cada una corre en su propia transacción: o entra completa o no entra.
func Migrate(ctx context.Context, pool *pgxpool.Pool) error {
	if _, err := pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version    TEXT PRIMARY KEY,
		applied_at TIMESTAMPTZ NOT NULL DEFAULT now())`); err != nil {
		return fmt.Errorf("crear schema_migrations: %w", err)
	}

	files, err := fs.Glob(migrations, "migrations/*.sql")
	if err != nil {
		return err
	}
	sort.Strings(files)

	for _, f := range files {
		var exists bool
		if err := pool.QueryRow(ctx,
			`SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE version = $1)`, f,
		).Scan(&exists); err != nil {
			return err
		}
		if exists {
			continue
		}

		if err := apply(ctx, pool, f); err != nil {
			return fmt.Errorf("migración %s: %w", f, err)
		}
		slog.Info("migración aplicada", "archivo", f)
	}
	return nil
}

// apply corre una migración en su propia transacción. Va en una función
// aparte porque defer se ejecuta al salir de la FUNCIÓN, no del ciclo.
func apply(ctx context.Context, pool *pgxpool.Pool, file string) error {
	sql, err := migrations.ReadFile(file)
	if err != nil {
		return err
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) // si ya hubo Commit, no hace nada

	if _, err := tx.Exec(ctx, string(sql)); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO schema_migrations (version) VALUES ($1)`, file); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
