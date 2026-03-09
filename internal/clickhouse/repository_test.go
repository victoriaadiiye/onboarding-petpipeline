//go:build integration

package clickhouse_test

import (
	"context"
	"testing"
	"time"

	chdriver "github.com/ClickHouse/clickhouse-go/v2"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/google/uuid"
	chrepo "github.com/vuifhaolain/onboarding/internal/clickhouse"
	"github.com/vuifhaolain/onboarding/internal/pet"
)

func setupRepo(t *testing.T) *chrepo.Repository {
	t.Helper()

	conn, err := chdriver.Open(&chdriver.Options{
		Addr: []string{"localhost:9000"},
	})
	if err != nil {
		t.Fatalf("open clickhouse: %v", err)
	}
	t.Cleanup(func() { conn.Close() })

	ctx := context.Background()
	if err := conn.Exec(ctx, "TRUNCATE TABLE pets"); err != nil {
		t.Fatalf("truncate: %v", err)
	}

	return chrepo.NewRepository(conn)
}

func TestInsertAndGetByID(t *testing.T) {
	repo := setupRepo(t)
	ctx := context.Background()

	p := pet.Pet{
		ID:       uuid.New().String(),
		Name:     "Biscuit",
		Species:  "cat",
		Breed:    "tabby",
		Age:      4,
		WeightKg: 5.2,
	}

	if err := repo.Insert(ctx, p); err != nil {
		t.Fatalf("insert: %v", err)
	}

	got, err := repo.GetByID(ctx, p.ID)
	if err != nil {
		t.Fatalf("get by id: %v", err)
	}

	if diff := cmp.Diff(p, got, cmpopts.IgnoreFields(pet.Pet{}, "IngestedAt")); diff != "" {
		t.Errorf("pet mismatch (-want +got):\n%s", diff)
	}
}

func TestGetByIDNotFound(t *testing.T) {
	repo := setupRepo(t)
	ctx := context.Background()

	_, err := repo.GetByID(ctx, uuid.New().String())
	if err == nil {
		t.Fatal("expected error for non-existent ID")
	}
}

func TestListOrderAndLimit(t *testing.T) {
	repo := setupRepo(t)
	ctx := context.Background()

	for i, name := range []string{"Alpha", "Beta", "Gamma"} {
		p := pet.Pet{
			ID:      uuid.New().String(),
			Name:    name,
			Species: "dog",
			Age:     uint8(i + 1),
		}
		if err := repo.Insert(ctx, p); err != nil {
			t.Fatalf("insert %s: %v", name, err)
		}
		time.Sleep(100 * time.Millisecond) // ensure distinct ingested_at
	}

	pets, err := repo.List(ctx, "", 2)
	if err != nil {
		t.Fatalf("list: %v", err)
	}

	if len(pets) != 2 {
		t.Fatalf("got %d pets, want 2", len(pets))
	}

	// Most recent first
	if pets[0].Name != "Gamma" {
		t.Errorf("first pet = %s, want Gamma", pets[0].Name)
	}
}

func TestListEmptyResult(t *testing.T) {
	repo := setupRepo(t)
	ctx := context.Background()

	pets, err := repo.List(ctx, "", 10)
	if err != nil {
		t.Fatalf("list: %v", err)
	}

	if pets == nil {
		t.Fatal("expected non-nil empty slice")
	}
	if len(pets) != 0 {
		t.Fatalf("got %d pets, want 0", len(pets))
	}
}

func TestListWithSpeciesFilter(t *testing.T) {
	repo := setupRepo(t)
	ctx := context.Background()

	for _, s := range []struct {
		name    string
		species string
	}{
		{"Biscuit", "cat"},
		{"Rex", "dog"},
		{"Whiskers", "cat"},
	} {
		p := pet.Pet{ID: uuid.New().String(), Name: s.name, Species: s.species}
		if err := repo.Insert(ctx, p); err != nil {
			t.Fatalf("insert: %v", err)
		}
	}

	cats, err := repo.List(ctx, "cat", 50)
	if err != nil {
		t.Fatalf("list cats: %v", err)
	}

	if len(cats) != 2 {
		t.Fatalf("got %d cats, want 2", len(cats))
	}

	all, err := repo.List(ctx, "", 50)
	if err != nil {
		t.Fatalf("list all: %v", err)
	}

	if len(all) != 3 {
		t.Fatalf("got %d pets, want 3", len(all))
	}
}
