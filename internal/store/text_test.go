package store

import "testing"

func TestFold(t *testing.T) {
	tests := map[string]string{ // en Go un map también sirve como tabla de casos
		"Azúcar":       "azucar",
		"  JAMÓN  ":    "jamon",
		"Piñones":      "pinones",
		"Cajón de Pan": "cajon de pan",
		"crème brûlée": "creme brulee",
		"":             "",
	}
	for in, want := range tests {
		if got := fold(in); got != want {
			t.Errorf("fold(%q) = %q, want %q", in, got, want)
		}
	}
}
