package store

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"casa/internal/seed"
)

// Estados de un producto.
const (
	StatusOK  = "ok"  // hay
	StatusLow = "low" // queda poco
	StatusOut = "out" // se acabó
)

type Spot struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type Product struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	PlaceID   *int64    `json:"place_id"`
	SpotID    *int64    `json:"spot_id"`
	Where     string    `json:"where"` // "Refri › Puerta": la respuesta a "¿dónde está?"
	Status    string    `json:"status"`
	UpdatedBy *string   `json:"updated_by"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Place struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Enabled     bool      `json:"enabled"`
	Spots       []Spot    `json:"spots"`
	Products    []Product `json:"products"`
}

// Pantry es la despensa completa, agrupada por lugar.
type Pantry struct {
	Places         []Place   `json:"places"`          // lugares activos con sus productos
	Unplaced       []Product `json:"unplaced"`        // sin lugar, o cuyo lugar está deshabilitado
	DisabledPlaces []Place   `json:"disabled_places"` // para poder reactivarlos (sin productos)
}

// ── Lectura ───────────────────────────────────────────────────────────

// Pantry devuelve la despensa. Con query, solo los productos que coinciden
// (sin importar mayúsculas ni acentos) y solo los lugares que tienen alguno.
func (s *Store) Pantry(ctx context.Context, hh int64, query string) (Pantry, error) {
	q := fold(query)
	return s.loadPantry(ctx, hh, q != "", func(p Product) bool {
		return q == "" || strings.Contains(fold(p.Name), q)
	})
}

// Shopping es la lista de compras: lo que queda poco o se acabó,
// agrupado por lugar (así se sabe dónde guardarlo al volver).
func (s *Store) Shopping(ctx context.Context, hh int64) (Pantry, error) {
	return s.loadPantry(ctx, hh, true, func(p Product) bool { return p.Status != StatusOK })
}

// loadPantry hace 3 consultas sencillas y arma el árbol en Go.
// keep es una función que se pasa como parámetro: decide qué productos entran.
func (s *Store) loadPantry(ctx context.Context, hh int64, prune bool, keep func(Product) bool) (Pantry, error) {
	// Slices vacíos (no nil) para que el JSON diga [] y no null.
	out := Pantry{Places: []Place{}, Unplaced: []Product{}, DisabledPlaces: []Place{}}

	rows, err := s.db.Query(ctx,
		`SELECT id, name, description, NOT disabled FROM places WHERE household_id = $1 ORDER BY sort, id`, hh)
	if err != nil {
		return out, err
	}
	all, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Place, error) {
		p := Place{Spots: []Spot{}, Products: []Product{}}
		return p, r.Scan(&p.ID, &p.Name, &p.Description, &p.Enabled)
	})
	if err != nil {
		return out, err
	}
	for _, p := range all {
		if p.Enabled {
			out.Places = append(out.Places, p)
		} else {
			out.DisabledPlaces = append(out.DisabledPlaces, p)
		}
	}
	// id del lugar → puntero al lugar dentro de out. Los slices ya no crecen,
	// así que los punteros siguen siendo válidos.
	byID := make(map[int64]*Place, len(all))
	for i := range out.Places {
		byID[out.Places[i].ID] = &out.Places[i]
	}
	for i := range out.DisabledPlaces {
		byID[out.DisabledPlaces[i].ID] = &out.DisabledPlaces[i]
	}

	rows, err = s.db.Query(ctx, `
		SELECT s.id, s.name, s.place_id FROM spots s
		JOIN places p ON p.id = s.place_id
		WHERE p.household_id = $1 ORDER BY s.sort, s.id`, hh)
	if err != nil {
		return out, err
	}
	spotName := map[int64]string{}
	var (
		sp      Spot
		placeID int64
	)
	_, err = pgx.ForEachRow(rows, []any{&sp.ID, &sp.Name, &placeID}, func() error {
		pl := byID[placeID]
		pl.Spots = append(pl.Spots, sp) // se agrega una copia de sp
		spotName[sp.ID] = sp.Name
		return nil
	})
	if err != nil {
		return out, err
	}

	rows, err = s.db.Query(ctx, `
		SELECT pr.id, pr.name, pr.place_id, pr.spot_id, pr.status, u.name, pr.updated_at
		FROM products pr
		LEFT JOIN users u ON u.id = pr.updated_by
		WHERE pr.household_id = $1
		ORDER BY lower(pr.name)`, hh)
	if err != nil {
		return out, err
	}
	products, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Product, error) {
		var p Product
		err := r.Scan(&p.ID, &p.Name, &p.PlaceID, &p.SpotID, &p.Status, &p.UpdatedBy, &p.UpdatedAt)
		return p, err
	})
	if err != nil {
		return out, err
	}

	for _, p := range products {
		if !keep(p) {
			continue
		}
		if p.PlaceID == nil {
			p.Where = "Sin lugar"
			out.Unplaced = append(out.Unplaced, p)
			continue
		}
		pl := byID[*p.PlaceID]
		if !pl.Enabled {
			// No se pierde: aparece aparte, diciendo dónde estaba.
			p.Where = pl.Name + " (deshabilitado)"
			out.Unplaced = append(out.Unplaced, p)
			continue
		}
		p.Where = pl.Name
		if p.SpotID != nil {
			p.Where += " › " + spotName[*p.SpotID]
		}
		pl.Products = append(pl.Products, p)
	}

	if prune {
		out.Places = slices.DeleteFunc(out.Places, func(p Place) bool { return len(p.Products) == 0 })
	}
	return out, nil
}

// ── Lugares y ubicaciones ─────────────────────────────────────────────

type PlaceInput struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

func (in *PlaceInput) normalize() error {
	in.Name = strings.TrimSpace(in.Name)
	in.Description = strings.TrimSpace(in.Description)
	if in.Name == "" || utf8.RuneCountInString(in.Name) > 40 {
		return invalid("el nombre del lugar debe tener entre 1 y 40 caracteres")
	}
	if utf8.RuneCountInString(in.Description) > 200 {
		return invalid("la descripción puede tener hasta 200 caracteres")
	}
	return nil
}

func (s *Store) CreatePlace(ctx context.Context, hh int64, in PlaceInput) error {
	if err := in.normalize(); err != nil {
		return err
	}
	_, err := insertPlace(ctx, s.db, hh, in)
	return err
}

func (s *Store) UpdatePlace(ctx context.Context, hh, id int64, in PlaceInput) error {
	if err := in.normalize(); err != nil {
		return err
	}
	tag, err := s.db.Exec(ctx,
		`UPDATE places SET name = $3, description = $4 WHERE id = $1 AND household_id = $2`,
		id, hh, in.Name, in.Description)
	if isUniqueViolation(err) {
		return invalid("ya existe un lugar llamado %q", in.Name)
	}
	return affected(tag.RowsAffected(), err)
}

// SetPlaceEnabled deshabilita o reactiva un lugar. Los lugares no se borran:
// sus productos y ubicaciones se conservan y vuelven al reactivarlo.
func (s *Store) SetPlaceEnabled(ctx context.Context, hh, id int64, enabled bool) error {
	tag, err := s.db.Exec(ctx,
		`UPDATE places SET disabled = $3 WHERE id = $1 AND household_id = $2`, id, hh, !enabled)
	return affected(tag.RowsAffected(), err)
}

func (s *Store) CreateSpot(ctx context.Context, hh, placeID int64, name string) error {
	name, err := spotName(name)
	if err != nil {
		return err
	}
	// INSERT ... SELECT: solo inserta si el lugar es de este hogar.
	tag, err := s.db.Exec(ctx, `
		INSERT INTO spots (place_id, name, sort)
		SELECT p.id, $3, COALESCE((SELECT max(sort) + 1 FROM spots WHERE place_id = p.id), 0)
		FROM places p WHERE p.id = $1 AND p.household_id = $2`, placeID, hh, name)
	if isUniqueViolation(err) {
		return invalid("ya existe la ubicación %q en ese lugar", name)
	}
	return affected(tag.RowsAffected(), err)
}

func (s *Store) UpdateSpot(ctx context.Context, hh, id int64, name string) error {
	name, err := spotName(name)
	if err != nil {
		return err
	}
	tag, err := s.db.Exec(ctx, `
		UPDATE spots s SET name = $3 FROM places p
		WHERE s.id = $1 AND p.id = s.place_id AND p.household_id = $2`, id, hh, name)
	if isUniqueViolation(err) {
		return invalid("ya existe la ubicación %q en ese lugar", name)
	}
	return affected(tag.RowsAffected(), err)
}

func (s *Store) DeleteSpot(ctx context.Context, hh, id int64) error {
	tag, err := s.db.Exec(ctx, `
		DELETE FROM spots s USING places p
		WHERE s.id = $1 AND p.id = s.place_id AND p.household_id = $2`, id, hh)
	return affected(tag.RowsAffected(), err)
}

func spotName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > 40 {
		return "", invalid("el nombre de la ubicación debe tener entre 1 y 40 caracteres")
	}
	return name, nil
}

// ── Productos ─────────────────────────────────────────────────────────

type ProductInput struct {
	Name    string `json:"name"`
	PlaceID *int64 `json:"place_id"`
	SpotID  *int64 `json:"spot_id"` // si viene, el lugar se deduce de la ubicación
	Status  string `json:"status"`  // solo al crear; vacío = "ok"
}

func (s *Store) CreateProduct(ctx context.Context, hh, userID int64, in ProductInput) error {
	if in.Status == "" {
		in.Status = StatusOK
	}
	if err := s.prepareProduct(ctx, hh, &in); err != nil {
		return err
	}
	if err := checkStatus(in.Status); err != nil {
		return err
	}
	_, err := s.db.Exec(ctx, `
		INSERT INTO products (household_id, name, place_id, spot_id, status, updated_by)
		VALUES ($1, $2, $3, $4, $5, $6)`, hh, in.Name, in.PlaceID, in.SpotID, in.Status, userID)
	if isUniqueViolation(err) {
		return invalid("ya existe un producto llamado %q", in.Name)
	}
	return err
}

// UpdateProduct cambia nombre y lugar (el estado se cambia con SetProductStatus).
func (s *Store) UpdateProduct(ctx context.Context, hh, id int64, in ProductInput) error {
	if err := s.prepareProduct(ctx, hh, &in); err != nil {
		return err
	}
	tag, err := s.db.Exec(ctx, `
		UPDATE products SET name = $3, place_id = $4, spot_id = $5
		WHERE id = $1 AND household_id = $2`, id, hh, in.Name, in.PlaceID, in.SpotID)
	if isUniqueViolation(err) {
		return invalid("ya existe un producto llamado %q", in.Name)
	}
	return affected(tag.RowsAffected(), err)
}

// SetProductStatus: hay / queda poco / se acabó. Guarda quién lo marcó.
func (s *Store) SetProductStatus(ctx context.Context, hh, userID, id int64, status string) error {
	if err := checkStatus(status); err != nil {
		return err
	}
	tag, err := s.db.Exec(ctx, `
		UPDATE products SET status = $3, updated_by = $4, updated_at = now()
		WHERE id = $1 AND household_id = $2`, id, hh, status, userID)
	return affected(tag.RowsAffected(), err)
}

func (s *Store) DeleteProduct(ctx context.Context, hh, id int64) error {
	tag, err := s.db.Exec(ctx, `DELETE FROM products WHERE id = $1 AND household_id = $2`, id, hh)
	return affected(tag.RowsAffected(), err)
}

// prepareProduct valida el nombre y que el lugar/ubicación sean de este hogar.
func (s *Store) prepareProduct(ctx context.Context, hh int64, in *ProductInput) error {
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" || utf8.RuneCountInString(in.Name) > 60 {
		return invalid("el nombre del producto debe tener entre 1 y 60 caracteres")
	}

	if in.SpotID != nil {
		var (
			placeID  int64
			disabled bool
		)
		err := s.db.QueryRow(ctx, `
			SELECT s.place_id, p.disabled FROM spots s JOIN places p ON p.id = s.place_id
			WHERE s.id = $1 AND p.household_id = $2`, *in.SpotID, hh).Scan(&placeID, &disabled)
		if errors.Is(err, pgx.ErrNoRows) {
			return invalid("esa ubicación no existe")
		}
		if err != nil {
			return err
		}
		if in.PlaceID != nil && *in.PlaceID != placeID {
			return invalid("esa ubicación no pertenece a ese lugar")
		}
		if disabled {
			return invalid("ese lugar está deshabilitado")
		}
		in.PlaceID = &placeID
		return nil
	}

	if in.PlaceID != nil {
		var disabled bool
		err := s.db.QueryRow(ctx,
			`SELECT disabled FROM places WHERE id = $1 AND household_id = $2`, *in.PlaceID, hh,
		).Scan(&disabled)
		if errors.Is(err, pgx.ErrNoRows) {
			return invalid("ese lugar no existe")
		}
		if err != nil {
			return err
		}
		if disabled {
			return invalid("ese lugar está deshabilitado")
		}
	}
	return nil
}

func checkStatus(st string) error {
	switch st {
	case StatusOK, StatusLow, StatusOut:
		return nil
	}
	return invalid("estado inválido %q (usa ok, low u out)", st)
}

// affected convierte "0 filas cambiadas" en ErrNotFound.
func affected(n int64, err error) error {
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// ── Datos iniciales ───────────────────────────────────────────────────

func insertPlace(ctx context.Context, q querier, hh int64, in PlaceInput) (int64, error) {
	var id int64
	err := q.QueryRow(ctx, `
		INSERT INTO places (household_id, name, description, sort)
		VALUES ($1, $2, $3, COALESCE((SELECT max(sort) + 1 FROM places WHERE household_id = $1), 0))
		RETURNING id`, hh, in.Name, in.Description).Scan(&id)
	if isUniqueViolation(err) {
		return 0, invalid("ya existe un lugar llamado %q", in.Name)
	}
	return id, err
}

func seedPlaces(ctx context.Context, q querier, hh int64) error {
	for _, p := range seed.Places {
		id, err := insertPlace(ctx, q, hh, PlaceInput{Name: p.Name, Description: p.Description})
		if err != nil {
			return err
		}
		for i, name := range p.Spots {
			if _, err := q.Exec(ctx,
				`INSERT INTO spots (place_id, name, sort) VALUES ($1, $2, $3)`, id, name, i); err != nil {
				return err
			}
		}
	}
	return nil
}

// EnsurePantry crea los lugares iniciales si el hogar no tiene ninguno
// (para hogares creados antes de que existiera la despensa).
func (s *Store) EnsurePantry(ctx context.Context, hh int64) (bool, error) {
	var n int
	if err := s.db.QueryRow(ctx, `SELECT count(*) FROM places WHERE household_id = $1`, hh).Scan(&n); err != nil {
		return false, err
	}
	if n > 0 {
		return false, nil
	}
	return true, seedPlaces(ctx, s.db, hh)
}
