package clickhouse

import (
	"context"
	"errors"
	"fmt"

	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	"github.com/vuifhaolain/onboarding/internal/pet"
)

var ErrNotFound = errors.New("pet not found")

type Repository struct {
	conn driver.Conn
}

func NewRepository(conn driver.Conn) *Repository {
	return &Repository{conn: conn}
}

// Insert writes to the species-specific table (pets_cat, pets_dog, etc.).
func (r *Repository) Insert(ctx context.Context, p pet.Pet) error {
	table := "pets_" + pet.NormalizeSpecies(p.Species)
	query := fmt.Sprintf(
		"INSERT INTO %s (id, name, species, breed, age, weight_kg) VALUES (?, ?, ?, ?, ?, ?)",
		table,
	)
	err := r.conn.Exec(ctx, query, p.ID, p.Name, p.Species, p.Breed, p.Age, p.WeightKg)
	if err != nil {
		return fmt.Errorf("insert pet into %s: %w", table, err)
	}
	return nil
}

func (r *Repository) List(ctx context.Context, species string, limit int) ([]pet.Pet, error) {
	if limit <= 0 {
		limit = 50
	}

	var (
		query string
		args  []any
	)

	if species != "" {
		table := "pets_" + pet.NormalizeSpecies(species)
		query = fmt.Sprintf(
			"SELECT id, name, species, breed, age, weight_kg, ingested_at FROM %s ORDER BY ingested_at DESC LIMIT ?",
			table,
		)
		args = []any{limit}
	} else {
		query = "SELECT id, name, species, breed, age, weight_kg, ingested_at FROM pets_all ORDER BY ingested_at DESC LIMIT ?"
		args = []any{limit}
	}

	rows, err := r.conn.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list pets: %w", err)
	}
	defer rows.Close()

	pets := []pet.Pet{}
	for rows.Next() {
		var p pet.Pet
		if err := rows.Scan(&p.ID, &p.Name, &p.Species, &p.Breed, &p.Age, &p.WeightKg, &p.IngestedAt); err != nil {
			return nil, fmt.Errorf("scan pet: %w", err)
		}
		pets = append(pets, p)
	}

	return pets, nil
}

func (r *Repository) GetByID(ctx context.Context, id string) (pet.Pet, error) {
	row := r.conn.QueryRow(ctx,
		"SELECT id, name, species, breed, age, weight_kg, ingested_at FROM pets_all WHERE id = ?", id,
	)

	var p pet.Pet
	if err := row.Scan(&p.ID, &p.Name, &p.Species, &p.Breed, &p.Age, &p.WeightKg, &p.IngestedAt); err != nil {
		return pet.Pet{}, ErrNotFound
	}

	return p, nil
}
