FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .

FROM build AS build-ingest
RUN CGO_ENABLED=0 go build -o /bin/ingest ./cmd/ingest

FROM build AS build-consumer
RUN CGO_ENABLED=0 go build -o /bin/consumer ./cmd/consumer

FROM alpine:3 AS ingest
COPY --from=build-ingest /bin/ingest /bin/ingest
ENTRYPOINT ["/bin/ingest"]

FROM alpine:3 AS consumer
COPY --from=build-consumer /bin/consumer /bin/consumer
ENTRYPOINT ["/bin/consumer"]
