// Comando devseed: crea un hogar de demostración con dos personas, las
// tareas iniciales y la despensa. Solo para desarrollo; si ya existe, no
// lo duplica.
//
//	docker compose run --rm api go run ./cmd/devseed
package main

import (
	"context"
	"errors"
	"log/slog"
	"os"

	"casa/internal/config"
	"casa/internal/db"
	"casa/internal/store"
)

// Debe coincidir con DEV_USER_EMAIL en docker-compose.yml.
const demoEmail = "ana@demo.local"

func main() {
	ctx := context.Background()
	cfg, err := config.Load()
	check(err)
	pool, err := db.Open(ctx, cfg.DatabaseURL)
	check(err)
	defer pool.Close()
	check(db.Migrate(ctx, pool))

	st := store.New(pool, cfg.Location)
	if u, err := st.UserByEmail(ctx, demoEmail); err == nil {
		created, err := st.EnsurePantry(ctx, u.HouseholdID)
		check(err)
		slog.Info("el hogar de demostración ya existe", "lugares_creados", created)
		return
	} else if !errors.Is(err, store.ErrNotFound) {
		check(err)
	}

	// "!" no es un hash válido: nadie puede iniciar sesión con estas cuentas.
	users, err := st.CreateHousehold(ctx, "Casa demo", []store.NewUser{
		{Name: "Ana", Email: demoEmail, PasswordHash: "!"},
		{Name: "Beto", Email: "beto@demo.local", PasswordHash: "!"},
	})
	check(err)
	slog.Info("hogar de demostración creado", "usuarios", len(users))
}

func check(err error) {
	if err != nil {
		slog.Error("devseed", "err", err)
		os.Exit(1)
	}
}
