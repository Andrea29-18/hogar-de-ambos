package httpapi_test

import (
	"testing"

	"casa/internal/store"
)

func TestMostrarMarcadorEsDelHogar(t *testing.T) {
	e, users, _ := setup(t)
	beto := users[1].Email
	get := func(as string) *bool {
		t.Helper()
		var h store.Household
		if code := e.do("GET", "/api/household", as, nil, &h); code != 200 {
			t.Fatalf("GET /api/household = %d", code)
		}
		return h.ShowScoreboard
	}

	if v := get(""); v != nil {
		t.Fatalf("un hogar nuevo no ha decidido; llegó %v", *v)
	}
	// Lo que decide una persona vale para la otra, y se puede cambiar.
	for _, want := range []bool{false, true} {
		if code := e.do("PUT", "/api/household/scoreboard", "", map[string]bool{"enabled": want}, nil); code != 200 {
			t.Fatalf("PUT enabled=%v = %d", want, code)
		}
		if v := get(beto); v == nil || *v != want {
			t.Fatalf("Beto ve %v, quería %v", v, want)
		}
	}
	if code := e.do("PUT", "/api/household/scoreboard", "", map[string]any{}, nil); code != 400 {
		t.Fatalf("sin enabled = %d, quería 400", code)
	}

	// Otro hogar no se entera.
	other, _, _ := setup(t)
	var h store.Household
	other.do("GET", "/api/household", "", nil, &h)
	if h.ShowScoreboard != nil {
		t.Fatal("la decisión se pasó a otro hogar")
	}
}

func TestIntegrantesDelHogar(t *testing.T) {
	e, users, _ := setup(t)
	var h store.Household
	if code := e.do("GET", "/api/household", "", nil, &h); code != 200 {
		t.Fatalf("GET /api/household = %d", code)
	}
	// Solo las personas de este hogar, aunque la base tenga otros.
	if len(h.Members) != 2 || h.Members[0].ID != users[0].ID || h.Members[1].Name != "Beto" {
		t.Fatalf("integrantes = %+v", h.Members)
	}
}
