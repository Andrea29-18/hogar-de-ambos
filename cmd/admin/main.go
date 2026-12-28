// Comando admin: crea hogares y cuentas, y restablece contraseñas. No hay
// registro abierto en la API: las cuentas se crean solo con este comando.
//
// Cada cuenta recibe una contraseña temporal que se imprime en pantalla;
// la persona la cambia al entrar (PUT /api/me/password). Así ninguna
// contraseña real pasa por la terminal ni queda en el historial.
//
//	go run ./cmd/admin hogar -nombre "Nuestra casa" -persona "Ana:ana@correo.com" -persona "Beto:beto@correo.com"
//	go run ./cmd/admin contrasena -correo ana@correo.com
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net/mail"
	"os"
	"strings"

	"casa/internal/auth"
	"casa/internal/config"
	"casa/internal/db"
	"casa/internal/store"
)

const usage = `Uso:
  admin hogar -nombre "Nombre del hogar" -persona "Nombre:correo" [-persona ...]
  admin contrasena -correo correo@ejemplo.com
`

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		fmt.Fprint(os.Stderr, usage)
		return errors.New("falta el subcomando")
	}
	ctx := context.Background()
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
	st := store.New(pool, cfg.Location)

	switch args[0] {
	case "hogar":
		return createHousehold(ctx, st, args[1:])
	case "contrasena":
		return resetPassword(ctx, st, args[1:])
	default:
		fmt.Fprint(os.Stderr, usage)
		return fmt.Errorf("subcomando desconocido %q", args[0])
	}
}

// people junta los -persona repetidos. Implementa flag.Value.
type people []store.NewUser

func (p *people) String() string { return fmt.Sprint(len(*p)) }

func (p *people) Set(v string) error {
	name, email, ok := strings.Cut(v, ":")
	name, email = strings.TrimSpace(name), strings.TrimSpace(email)
	if !ok || name == "" {
		return errors.New(`usa el formato "Nombre:correo"`)
	}
	if _, err := mail.ParseAddress(email); err != nil {
		return fmt.Errorf("correo inválido %q", email)
	}
	*p = append(*p, store.NewUser{Name: name, Email: email})
	return nil
}

func createHousehold(ctx context.Context, st *store.Store, args []string) error {
	fs := flag.NewFlagSet("hogar", flag.ContinueOnError)
	name := fs.String("nombre", "", "nombre del hogar")
	var members people
	fs.Var(&members, "persona", `integrante como "Nombre:correo" (repetible)`)
	if err := fs.Parse(args); err != nil {
		return err
	}
	if strings.TrimSpace(*name) == "" || len(members) == 0 {
		return errors.New("faltan -nombre o -persona")
	}

	passwords := make([]string, len(members))
	for i := range members {
		passwords[i] = auth.TempPassword()
		hash, err := auth.HashPassword(passwords[i])
		if err != nil {
			return err
		}
		members[i].PasswordHash = hash
	}
	users, err := st.CreateHousehold(ctx, strings.TrimSpace(*name), members)
	if err != nil {
		return err
	}
	fmt.Printf("Hogar %q creado. Contraseñas temporales (cámbienlas al entrar):\n", *name)
	for i, u := range users {
		fmt.Printf("  %-12s %-30s %s\n", u.Name, u.Email, passwords[i])
	}
	return nil
}

func resetPassword(ctx context.Context, st *store.Store, args []string) error {
	fs := flag.NewFlagSet("contrasena", flag.ContinueOnError)
	email := fs.String("correo", "", "correo de la cuenta")
	if err := fs.Parse(args); err != nil {
		return err
	}
	u, err := st.UserByEmail(ctx, *email)
	if errors.Is(err, store.ErrNotFound) {
		return fmt.Errorf("no existe una cuenta con el correo %q", *email)
	} else if err != nil {
		return err
	}
	pw := auth.TempPassword()
	hash, err := auth.HashPassword(pw)
	if err != nil {
		return err
	}
	// nil: cierra todas sus sesiones.
	if err := st.SetPassword(ctx, u.ID, hash, nil); err != nil {
		return err
	}
	fmt.Printf("Contraseña temporal de %s (%s): %s\nSe cerraron sus sesiones abiertas.\n", u.Name, u.Email, pw)
	return nil
}
