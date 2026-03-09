package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/nats-io/nats.go/jetstream"
	"github.com/vuifhaolain/onboarding/internal/pet"
)

type PetWriter interface {
	Insert(ctx context.Context, p pet.Pet) error
}

type Consumer struct {
	writer PetWriter
	logger *slog.Logger
}

func NewConsumer(w PetWriter, logger *slog.Logger) *Consumer {
	return &Consumer{writer: w, logger: logger}
}

func (c *Consumer) HandleMessage(ctx context.Context, data []byte) error {
	var p pet.Pet
	if err := json.Unmarshal(data, &p); err != nil {
		return fmt.Errorf("unmarshal pet: %w", err)
	}

	if err := c.writer.Insert(ctx, p); err != nil {
		return fmt.Errorf("insert pet: %w", err)
	}

	return nil
}

func (c *Consumer) Run(ctx context.Context, cons jetstream.Consumer) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		default:
		}

		msg, err := cons.Next(jetstream.FetchMaxWait(1e9))
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			continue
		}

		if err := c.HandleMessage(ctx, msg.Data()); err != nil {
			c.logger.Error("failed to handle message", "error", err)
			msg.Nak()
			continue
		}

		msg.Ack()
	}
}
