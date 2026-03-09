package nats

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/nats-io/nats.go/jetstream"
	"github.com/vuifhaolain/onboarding/internal/pet"
)

type Publisher struct {
	js jetstream.JetStream
}

func NewPublisher(js jetstream.JetStream) *Publisher {
	return &Publisher{js: js}
}

func (p *Publisher) Publish(ctx context.Context, pe pet.Pet) error {
	data, err := json.Marshal(pe)
	if err != nil {
		return fmt.Errorf("marshal pet: %w", err)
	}

	subject := "pets." + pet.NormalizeSpecies(pe.Species)
	if _, err := p.js.Publish(ctx, subject, data); err != nil {
		return fmt.Errorf("publish to NATS: %w", err)
	}

	return nil
}

func EnsureStream(ctx context.Context, js jetstream.JetStream) error {
	_, err := js.CreateOrUpdateStream(ctx, jetstream.StreamConfig{
		Name:     "PETS",
		Subjects: []string{"pets.*"},
	})
	if err != nil {
		return fmt.Errorf("ensure PETS stream: %w", err)
	}
	return nil
}
