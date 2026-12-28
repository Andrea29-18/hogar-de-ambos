package store

import (
	"errors"
	"strings"
	"unicode"

	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

// fold prepara un texto para buscar: minúsculas y sin acentos,
// así "azucar" encuentra "Azúcar".
//
// NFD separa "ú" en "u" + "´"; runes.Remove quita las marcas (Mn).
func fold(s string) string {
	t := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
	out, _, err := transform.String(t, s)
	if err != nil {
		out = s
	}
	return strings.ToLower(strings.TrimSpace(out))
}

// isUniqueViolation: Postgres devuelve el código 23505 cuando un índice
// UNIQUE rechaza la fila. errors.As busca un *pgconn.PgError dentro del error.
func isUniqueViolation(err error) bool {
	var pg *pgconn.PgError
	return errors.As(err, &pg) && pg.Code == "23505"
}
