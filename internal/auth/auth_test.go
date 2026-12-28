package auth

import (
	"bytes"
	"strings"
	"testing"
)

func TestPassword(t *testing.T) {
	h, err := HashPassword("correcta-123")
	if err != nil {
		t.Fatal(err)
	}
	if !CheckPassword(h, "correcta-123") {
		t.Error("la contraseña correcta no pasó")
	}
	if CheckPassword(h, "incorrecta-123") {
		t.Error("una contraseña incorrecta pasó")
	}
	for _, hash := range []string{"", "!"} {
		if CheckPassword(hash, "lo-que-sea") {
			t.Errorf("el hash %q no debería aceptar nada", hash)
		}
	}
}

func TestPasswordRules(t *testing.T) {
	tests := []struct {
		pw string
		ok bool
	}{
		{"corta", false},
		{"1234567", false},
		{"12345678", true},
		{"ñañañaña", true}, // 8 caracteres aunque sean más bytes
		{strings.Repeat("a", 72), true},
		{strings.Repeat("a", 73), false},
	}
	for _, tt := range tests {
		_, err := HashPassword(tt.pw)
		if (err == nil) != tt.ok {
			t.Errorf("HashPassword(%q): err=%v, esperaba ok=%v", tt.pw, err, tt.ok)
		}
	}
}

func TestToken(t *testing.T) {
	tok, hash := NewToken()
	if len(tok) < 40 {
		t.Errorf("token muy corto: %q", tok)
	}
	if !bytes.Equal(hash, HashToken(tok)) {
		t.Error("el hash no coincide con el token")
	}
	if other, _ := NewToken(); other == tok {
		t.Error("dos tokens iguales")
	}
}

func TestTempPassword(t *testing.T) {
	pw := TempPassword()
	if len(pw) != 14 || pw[4] != '-' || pw[9] != '-' {
		t.Errorf("formato inesperado: %q", pw)
	}
	if _, err := HashPassword(pw); err != nil {
		t.Errorf("la contraseña temporal no cumple las reglas: %v", err)
	}
}
