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

	"casa/internal/auth"
	"casa/internal/config"
	"casa/internal/db"
	"casa/internal/store"
)

// Debe coincidir con DEV_USER_EMAIL en docker-compose.yml.
const demoEmail = "ana@demo.local"

// demoPassword es la contraseña de las dos cuentas de demostración, para
// probar el login en local. Es pública a propósito: solo para desarrollo.
const demoPassword = "demo-1234"

func main() {
	ctx := context.Background()
	cfg, err := config.Load()
	check(err)
	pool, err := db.Open(ctx, cfg.DatabaseURL)
	check(err)
	defer pool.Close()
	check(db.Migrate(ctx, pool))

	st := store.New(pool, cfg.Location)
	hash, err := auth.HashPassword(demoPassword)
	check(err)

	if u, err := st.UserByEmail(ctx, demoEmail); err == nil {
		created, err := st.EnsurePantry(ctx, u.HouseholdID)
		check(err)
		// Hogares creados antes del login no tenían contraseña.
		for _, email := range []string{demoEmail, "beto@demo.local"} {
			if m, old, err := st.Credentials(ctx, email); err == nil && old == "!" {
				check(st.SetPassword(ctx, m.ID, hash, nil))
			}
		}
		slog.Info("el hogar de demostración ya existe", "lugares_creados", created, "contraseña", demoPassword)
		return
	} else if !errors.Is(err, store.ErrNotFound) {
		check(err)
	}

	users, err := st.CreateHousehold(ctx, "Casa demo", []store.NewUser{
		{Name: "Ana", Email: demoEmail, PasswordHash: hash},
		{Name: "Beto", Email: "beto@demo.local", PasswordHash: hash},
	})
	check(err)
	slog.Info("hogar de demostración creado", "usuarios", len(users), "contraseña", demoPassword)
}

func check(err error) {
	if err != nil {
		slog.Error("devseed", "err", err)
		os.Exit(1)
	}
}
