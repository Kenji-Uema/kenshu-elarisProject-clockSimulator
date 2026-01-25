# clockEmulator

A small gRPC service that emulates time progression and publishes day-change events to RabbitMQ.

## What it does

- Emulates simulated time based on a configurable start date and time unit.
- Exposes `ClockService.Now` over gRPC.
- Emits a day-change event to RabbitMQ when the simulated date rolls over.

## Requirements

- Go 1.24+ (toolchain in `go.mod`)
- Docker (required for integration tests)
- Node.js + `npx` (required for `buf generate` via `make generate`)

## Configuration

All configuration is via environment variables.

### Core

- `START_TIME` (default: `2025-01-01`) Date in `YYYY-MM-DD`.
- `TIME_UNIT` (default: `1`) Allowed values: `1`, `5`, `10`, `30`.
  - The value represents how many real minutes equal one simulated day.
  - `1` means 1 real minute equals 1 simulated day.
  - `5` means 5 real minutes equals 1 simulated day.
  - `10` means 10 real minutes equals 1 simulated day.
  - `30` means 30 real minutes equals 1 simulated day.

### gRPC

- `GRPC_NETWORK` (default: `tcp`)
- `GRPC_ADDRESS` (default: `localhost`)
- `GRPC_PORT` (default: `50051`)

### HTTP

- `HTTP_ADDRESS` (default: `0.0.0.0`)
- `HTTP_PORT` (default: `8080`)

### RabbitMQ

- `RABBITMQ_URL` (default: `amqp://guest:guest@localhost:32190`)

### Day Change Exchange

- `DAY_CHANGE_EXCHANGE_NAME` (default: `ex.dayChange`)
- `DAY_CHANGE_EXCHANGE_KIND` (default: `direct`)
- `DAY_CHANGE_EXCHANGE_DURABLE` (default: `true`)
- `DAY_CHANGE_EXCHANGE_AUTO_DELETE` (default: `false`)
- `DAY_CHANGE_EXCHANGE_INTERNAL` (default: `false`)
- `DAY_CHANGE_EXCHANGE_NO_WAIT` (default: `false`)
- `DAY_CHANGE_EXCHANGE_CONFIRM_NOT_WAIT` (default: `false`)

## Build

```
make build
```

## Run

```
RABBITMQ_URL=amqp://guest:guest@localhost:5672 \
GRPC_ADDRESS=0.0.0.0 \
GRPC_PORT=50051 \
go run ./internal
```

## Health Endpoints

The service exposes HTTP endpoints for Kubernetes probes:

- `GET /healthz`: calls `ClockService.Now` over gRPC.
- `GET /readyz`: checks RabbitMQ and the OTEL collector (if enabled).

Defaults: `HTTP_ADDRESS=0.0.0.0`, `HTTP_PORT=8080`.

## Tests

Unit and integration tests:

```
make test
```

Run a single package:

```
GOCACHE=$(pwd)/.gocache go test ./internal/transport/grpc -run Integration -v
```

Integration tests use testcontainers and require Docker.

## gRPC API

Proto file: `api/proto/clockEmu/now.proto`

Service:

- `ClockService.Now(google.protobuf.Empty) -> NowResponse`

Response:

- `NowResponse.time` is a `google.protobuf.Timestamp` with the simulated time.

## RabbitMQ Events

The service publishes a day-change event to the `DAY_CHANGE_EXCHANGE_NAME` exchange.

Payload (JSON):

```
{"new_date":"YYYY-MM-DD"}
```

## Code Generation

```
make generate
```

This uses `buf` via `npx`, driven by `buf.yaml` and `buf.gen.yaml`.

## Docker

Build image:

```
docker build -t clock-emulator .
```

Run container:

```
docker run --rm \
  -e RABBITMQ_URL=amqp://guest:guest@host.docker.internal:5672 \
  -p 50051:50051 \
  clock-emulator
```

## Project Layout

- `internal/main.go`: service entrypoint
- `internal/app`: domain logic (clock emulator, event emitter)
- `internal/transport/grpc`: gRPC server
- `internal/infra/mq`: RabbitMQ integration
- `api/proto`: proto definitions

## Troubleshooting

- If tests fail with Go cache permission errors, run with:
  - `GOCACHE=$(pwd)/.gocache`
- If the gRPC server is not reachable in Docker, ensure `GRPC_ADDRESS=0.0.0.0`.
