// Comando server: arranca la API.
//
//	go run ./cmd/server
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"casa"
	"casa/internal/config"
	"casa/internal/db"
	"casa/internal/httpapi"
	"casa/internal/store"
)

func main() {
	if err := run(); err != nil {
		slog.Error("el servidor terminó con error", "err", err)
		os.Exit(1)
	}
}

// run devuelve error en vez de hacer os.Exit por todos lados: más fácil de leer y probar.
func run() error {
	// ctx se cancela al presionar Ctrl+C (o cuando el hosting manda SIGTERM).
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	pool, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	if err := db.Migrate(ctx, pool); err != nil {
		return err
	}

	if cfg.DevUserEmail != "" {
		slog.Warn("MODO DESARROLLO: sin login, actuando como", "email", cfg.DevUserEmail)
	}
	st := store.New(pool, cfg.Location)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           httpapi.New(pool, st, cfg.DevUserEmail).Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	// El servidor corre en otra goroutine; esta espera la señal de apagado.
	errc := make(chan error, 1)
	go func() {
		slog.Info("escuchando", "url", "http://localhost:"+cfg.Port, "version", casa.Version)
		errc <- srv.ListenAndServe()
	}()

	select {
	case err := <-errc:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
		slog.Info("apagando...")
	}

	// Apagado ordenado: deja terminar las peticiones en curso (máx. 10 s).
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}
