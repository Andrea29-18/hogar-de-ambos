// Package auth tiene las piezas de seguridad del login: hash de contraseñas,
// tokens de sesión y contraseñas temporales. No sabe nada de HTTP ni de SQL.
package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

const (
	MinPassword = 8
	maxPassword = 72 // bcrypt solo usa los primeros 72 bytes
	cost        = 12 // ~250 ms por intento: lento a propósito contra fuerza bruta
)

// ErrWeakPassword se devuelve cuando la contraseña no cumple las reglas.
var ErrWeakPassword = errors.New("la contraseña debe tener entre 8 y 72 caracteres")

// HashPassword devuelve el hash bcrypt de la contraseña. bcrypt incluye una
// "sal" aleatoria, así que la misma contraseña da hashes distintos.
func HashPassword(pw string) (string, error) {
	if utf8.RuneCountInString(pw) < MinPassword || len(pw) > maxPassword {
		return "", ErrWeakPassword
	}
	h, err := bcrypt.GenerateFromPassword([]byte(pw), cost)
	return string(h), err
}

// dummyHash sirve para gastar el mismo tiempo cuando el correo no existe,
// y así no revelar por el tiempo de respuesta qué correos están registrados.
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("no-es-una-contraseña"), cost)

// CheckPassword dice si pw corresponde al hash. Con hash vacío o inválido
// (por ejemplo "!", que se usa para cuentas sin contraseña) siempre es false.
func CheckPassword(hash, pw string) bool {
	if hash == "" {
		_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(pw))
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(pw)) == nil
}

// NewToken genera un token de sesión aleatorio (32 bytes) para la cookie y
// su hash, que es lo único que se guarda en la base de datos. Si alguien
// leyera la tabla de sesiones, no podría usarlas.
func NewToken() (token string, hash []byte) {
	b := make([]byte, 32)
	_, _ = rand.Read(b) // crypto/rand.Read nunca falla desde Go 1.24
	token = base64.RawURLEncoding.EncodeToString(b)
	return token, HashToken(token)
}

// HashToken calcula el hash de un token. SHA-256 basta (no hace falta
// bcrypt) porque el token ya es aleatorio y largo.
func HashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

// TempPassword genera una contraseña temporal fácil de dictar, para crear
// cuentas o restablecerlas. Sin letras que se confunden (0/O, 1/l/I).
func TempPassword() string {
	const alphabet = "abcdefghjkmnpqrstuvwxyz23456789"
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	out := make([]byte, 0, 14)
	for i, c := range b {
		if i > 0 && i%4 == 0 {
			out = append(out, '-')
		}
		out = append(out, alphabet[int(c)%len(alphabet)])
	}
	return string(out) // por ejemplo "k7mq-xr2p-9tah"
}
