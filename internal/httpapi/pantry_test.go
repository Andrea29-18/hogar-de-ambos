package httpapi_test

import (
	"fmt"
	"testing"

	"casa/internal/store"
)

func placeByName(t *testing.T, p store.Pantry, name string) store.Place {
	t.Helper()
	for _, pl := range p.Places {
		if pl.Name == name {
			return pl
		}
	}
	t.Fatalf("no encontré el lugar %q", name)
	return store.Place{}
}

func productByName(t *testing.T, p store.Pantry, name string) store.Product {
	t.Helper()
	for _, pl := range p.Places {
		for _, pr := range pl.Products {
			if pr.Name == name {
				return pr
			}
		}
	}
	for _, pr := range p.Unplaced {
		if pr.Name == name {
			return pr
		}
	}
	t.Fatalf("no encontré el producto %q", name)
	return store.Product{}
}

func TestDespensa(t *testing.T) {
	e, users, _ := setup(t)
	beto := users[1]

	var p store.Pantry
	if code := e.do("GET", "/api/pantry", "", nil, &p); code != 200 {
		t.Fatalf("GET /api/pantry = %d", code)
	}
	if len(p.Places) != 3 {
		t.Fatalf("esperaba 3 lugares iniciales, hay %d", len(p.Places))
	}
	alacena := placeByName(t, p, "Alacena")
	refri := placeByName(t, p, "Refri")
	mueble := placeByName(t, p, "Mueble largo")
	if len(refri.Spots) != 4 {
		t.Fatalf("el refri debería tener 4 ubicaciones, tiene %d", len(refri.Spots))
	}
	puerta := refri.Spots[2]

	t.Run("agregar productos", func(t *testing.T) {
		add := func(body map[string]any, want int) {
			t.Helper()
			if code := e.do("POST", "/api/products", "", body, &p); code != want {
				t.Errorf("POST %v = %d, esperaba %d", body, code, want)
			}
		}
		add(map[string]any{"name": "Azúcar", "place_id": alacena.ID}, 201)
		add(map[string]any{"name": "Leche", "spot_id": puerta.ID}, 201) // el lugar se deduce
		add(map[string]any{"name": "Focos", "place_id": mueble.ID, "status": "out"}, 201)
		add(map[string]any{"name": "azúcar"}, 400)                                              // duplicado
		add(map[string]any{"name": "Queso", "place_id": alacena.ID, "spot_id": puerta.ID}, 400) // ubicación de otro lugar
		add(map[string]any{"name": "Pan", "status": "mucho"}, 400)
		add(map[string]any{"name": ""}, 400)

		leche := productByName(t, p, "Leche")
		if leche.Where != "Refri › Puerta" || leche.PlaceID == nil || *leche.PlaceID != refri.ID {
			t.Errorf("leche: where=%q place=%v", leche.Where, leche.PlaceID)
		}
	})

	t.Run("¿dónde está? sin acentos ni mayúsculas", func(t *testing.T) {
		var res store.Pantry
		e.do("GET", "/api/pantry?q=AZUCAR", "", nil, &res)
		if len(res.Places) != 1 || len(res.Places[0].Products) != 1 || res.Places[0].Products[0].Where != "Alacena" {
			t.Errorf("búsqueda: %+v", res.Places)
		}
	})

	t.Run("lista de compras", func(t *testing.T) {
		leche := productByName(t, p, "Leche")
		path := fmt.Sprintf("/api/products/%d/status", leche.ID)
		if code := e.do("PUT", path, beto.Email, map[string]string{"status": "low"}, nil); code != 200 {
			t.Fatalf("marcar poco = %d", code)
		}

		var list store.Pantry
		e.do("GET", "/api/shopping", "", nil, &list)
		if len(list.Places) != 2 { // Refri (leche) y Mueble largo (focos)
			t.Fatalf("la lista debería tener 2 lugares, tiene %d", len(list.Places))
		}
		l := productByName(t, list, "Leche")
		if l.UpdatedBy == nil || *l.UpdatedBy != "Beto" {
			t.Errorf("leche marcada por %v, esperaba Beto", l.UpdatedBy)
		}

		e.do("PUT", path, "", map[string]string{"status": "ok"}, nil) // "ya lo compré"
		e.do("GET", "/api/shopping", "", nil, &list)
		if len(list.Places) != 1 {
			t.Errorf("después de comprar la leche quedan %d lugares", len(list.Places))
		}
	})

	t.Run("ubicaciones", func(t *testing.T) {
		path := fmt.Sprintf("/api/places/%d/spots", alacena.ID)
		if code := e.do("POST", path, "", map[string]string{"name": "Repisa de arriba"}, &p); code != 201 {
			t.Fatalf("crear ubicación = %d", code)
		}
		if code := e.do("POST", path, "", map[string]string{"name": "repisa de ARRIBA"}, nil); code != 400 {
			t.Errorf("ubicación duplicada = %d, esperaba 400", code)
		}
		repisa := placeByName(t, p, "Alacena").Spots[0]

		azucar := productByName(t, p, "Azúcar")
		body := map[string]any{"name": "Azúcar", "spot_id": repisa.ID}
		if code := e.do("PUT", fmt.Sprintf("/api/products/%d", azucar.ID), "", body, &p); code != 200 {
			t.Fatalf("mover azúcar = %d", code)
		}
		if w := productByName(t, p, "Azúcar").Where; w != "Alacena › Repisa de arriba" {
			t.Errorf("azúcar está en %q", w)
		}

		e.do("DELETE", fmt.Sprintf("/api/spots/%d", repisa.ID), "", nil, &p)
		if w := productByName(t, p, "Azúcar").Where; w != "Alacena" {
			t.Errorf("al borrar la ubicación, azúcar quedó en %q", w)
		}
	})

	t.Run("deshabilitar un lugar conserva sus productos", func(t *testing.T) {
		path := fmt.Sprintf("/api/places/%d/enabled", mueble.ID)
		if code := e.do("PUT", path, "", map[string]bool{"enabled": false}, &p); code != 200 {
			t.Fatalf("deshabilitar = %d", code)
		}
		if len(p.Places) != 2 || len(p.DisabledPlaces) != 1 || p.DisabledPlaces[0].Name != "Mueble largo" {
			t.Errorf("activos=%d deshabilitados=%+v", len(p.Places), p.DisabledPlaces)
		}
		if len(p.Unplaced) != 1 || p.Unplaced[0].Where != "Mueble largo (deshabilitado)" {
			t.Errorf("sin lugar: %+v", p.Unplaced)
		}
		if code := e.do("POST", "/api/products", "", map[string]any{"name": "Pilas", "place_id": mueble.ID}, nil); code != 400 {
			t.Errorf("agregar a lugar deshabilitado = %d, esperaba 400", code)
		}

		e.do("PUT", path, "", map[string]bool{"enabled": true}, &p)
		if len(p.Places) != 3 || len(p.Unplaced) != 0 {
			t.Errorf("al reactivar: activos=%d sin lugar=%d", len(p.Places), len(p.Unplaced))
		}
		if w := productByName(t, p, "Focos").Where; w != "Mueble largo" {
			t.Errorf("focos quedó en %q", w)
		}
	})

	t.Run("otro hogar no toca mi despensa", func(t *testing.T) {
		otro, _, _ := setup(t)
		leche := productByName(t, p, "Leche")
		path := fmt.Sprintf("/api/products/%d/status", leche.ID)
		if code := otro.do("PUT", path, "", map[string]string{"status": "out"}, nil); code != 404 {
			t.Errorf("cambiar producto ajeno = %d, esperaba 404", code)
		}
		if code := otro.do("POST", "/api/products", "", map[string]any{"name": "X", "place_id": alacena.ID}, nil); code != 400 {
			t.Errorf("usar lugar ajeno = %d, esperaba 400", code)
		}
	})
}
