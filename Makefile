.PHONY: build test lint up down logs clean k3d-up k3d-down

build:
	go build ./cmd/ingest
	go build ./cmd/consumer
	go build ./cmd/loadgen

test:
	go test -race ./...

lint:
	go vet ./...

up:
	docker compose up --build -d

down:
	docker compose down -v

logs:
	docker compose logs -f

clean:
	go clean
	rm -f ingest consumer loadgen

K3D_CLUSTER := pet-pipeline
K3D_PORT := 8280

k3d-up:
	@k3d cluster list | grep -q $(K3D_CLUSTER) || k3d cluster create $(K3D_CLUSTER) -p "$(K3D_PORT):80@loadbalancer"
	docker compose build
	k3d image import onboarding-ingest:latest onboarding-consumer:latest -c $(K3D_CLUSTER)
	kubectl apply -f k8s/
	@echo "Waiting for pods to be ready..."
	kubectl wait --for=condition=ready pod -l app=nats --timeout=90s
	kubectl wait --for=condition=ready pod -l app=clickhouse --timeout=90s
	kubectl wait --for=condition=ready pod -l app=ingest --timeout=90s
	kubectl wait --for=condition=ready pod -l app=consumer --timeout=90s
	@echo "All pods ready. Ingest API: http://localhost:$(K3D_PORT)"

k3d-down:
	k3d cluster delete $(K3D_CLUSTER)
