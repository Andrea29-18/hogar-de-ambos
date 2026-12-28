// Package config lee la configuración de variables de entorno.
package config

import (
	"fmt"
	"os"
	"time"

	_ "time/tzdata" // incluye las zonas horarias en el binario (Windows no siempre las trae)
)

type Config struct {
	Port        string
	DatabaseURL string
	Location    *time.Location // zona horaria de la casa: define cuándo empieza "hoy"
	// DevUserEmail: SOLO desarrollo. Si está definido, la API actúa como ese
	// usuario sin login. Nunca se define en producción.
	DevUserEmail string
}

func Load() (Config, error) {
	tz := env("APP_TIMEZONE", "America/Mexico_City")
	loc, err := time.LoadLocation(tz)
	if err != nil {
		return Config{}, fmt.Errorf("APP_TIMEZONE %q: %w", tz, err)
	}
	return Config{
		Port:         env("PORT", "8080"),
		DatabaseURL:  env("DATABASE_URL", "postgres://casa:casa@localhost:5433/casa?sslmode=disable"),
		Location:     loc,
		DevUserEmail: os.Getenv("DEV_USER_EMAIL"),
	}, nil
}

func env(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return def
}
