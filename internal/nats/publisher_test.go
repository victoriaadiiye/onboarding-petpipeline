package nats_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	natsclient "github.com/vuifhaolain/onboarding/internal/nats"
	"github.com/vuifhaolain/onboarding/internal/pet"

	natsserver "github.com/nats-io/nats-server/v2/server"
	natsgo "github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

func startTestServer(t *testing.T) (*natsserver.Server, jetstream.JetStream) {
	t.Helper()

	opts := &natsserver.Options{
		Host:      "127.0.0.1",
		Port:      -1,
		JetStream: true,
		StoreDir:  t.TempDir(),
	}
	srv, err := natsserver.NewServer(opts)
	if err != nil {
		t.Fatalf("start nats server: %v", err)
	}
	srv.Start()
	t.Cleanup(srv.Shutdown)

	if !srv.ReadyForConnections(5e9) {
		t.Fatal("nats server not ready")
	}

	nc, err := natsgo.Connect(srv.ClientURL())
	if err != nil {
		t.Fatalf("connect to nats: %v", err)
	}
	t.Cleanup(nc.Close)

	js, err := jetstream.New(nc)
	if err != nil {
		t.Fatalf("create jetstream: %v", err)
	}

	return srv, js
}

func TestPublishRoutesbySpecies(t *testing.T) {
	_, js := startTestServer(t)
	ctx := context.Background()

	if err := natsclient.EnsureStream(ctx, js); err != nil {
		t.Fatalf("ensure stream: %v", err)
	}

	pub := natsclient.NewPublisher(js)

	tests := map[string]struct {
		pet         pet.Pet
		wantSubject string
	}{
		"known species cat": {
			pet:         pet.Pet{ID: "1", Name: "Biscuit", Species: "cat", Breed: "tabby", Age: 4, WeightKg: 5.2},
			wantSubject: "pets.cat",
		},
		"known species dog": {
			pet:         pet.Pet{ID: "2", Name: "Buddy", Species: "dog", Breed: "labrador", Age: 3, WeightKg: 25.0},
			wantSubject: "pets.dog",
		},
		"unknown species routes to other": {
			pet:         pet.Pet{ID: "3", Name: "Slinky", Species: "snake", Breed: "corn snake", Age: 2, WeightKg: 0.5},
			wantSubject: "pets.other",
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if err := pub.Publish(ctx, tc.pet); err != nil {
				t.Fatalf("publish: %v", err)
			}

			cons, err := js.CreateConsumer(ctx, "PETS", jetstream.ConsumerConfig{
				DeliverPolicy: jetstream.DeliverLastPolicy,
				FilterSubject: tc.wantSubject,
			})
			if err != nil {
				t.Fatalf("create consumer: %v", err)
			}

			msg, err := cons.Next()
			if err != nil {
				t.Fatalf("next message: %v", err)
			}

			if msg.Subject() != tc.wantSubject {
				t.Errorf("subject = %q, want %q", msg.Subject(), tc.wantSubject)
			}

			var got pet.Pet
			if err := json.Unmarshal(msg.Data(), &got); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}

			if diff := cmp.Diff(tc.pet, got, cmpopts.IgnoreFields(pet.Pet{}, "IngestedAt")); diff != "" {
				t.Errorf("published pet mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestEnsureStream(t *testing.T) {
	_, js := startTestServer(t)
	ctx := context.Background()

	if err := natsclient.EnsureStream(ctx, js); err != nil {
		t.Fatalf("first call: %v", err)
	}

	// Idempotent
	if err := natsclient.EnsureStream(ctx, js); err != nil {
		t.Fatalf("second call: %v", err)
	}

	// Verify wildcard subjects
	stream, err := js.Stream(ctx, "PETS")
	if err != nil {
		t.Fatalf("get stream: %v", err)
	}
	info := stream.CachedInfo()
	if len(info.Config.Subjects) != 1 || info.Config.Subjects[0] != "pets.*" {
		t.Errorf("subjects = %v, want [pets.*]", info.Config.Subjects)
	}
}
