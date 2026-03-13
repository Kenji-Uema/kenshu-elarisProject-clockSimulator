# clockSimulator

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

- `START_TIME` Date in `YYYY-MM-DD` or RFC3339.
- `TIME_UNIT` Allowed values: `1`, `5`, `10`, `30`.
  - The value represents how many real minutes equal one simulated day.
  - `1` means 1 real minute equals 1 simulated day.
  - `5` means 5 real minutes equals 1 simulated day.
  - `10` means 10 real minutes equals 1 simulated day.
  - `30` means 30 real minutes equals 1 simulated day.
- `SERVICE_NAME` Service name for telemetry resource attributes.
- `VERSION` Service version for telemetry resource attributes.

### gRPC

- `GRPC_NETWORK`
- `GRPC_ADDRESS`
- `GRPC_PORT`

### HTTP

- `PROBE_HTTP_ADDRESS`
- `PROBE_HTTP_PORT`

### RabbitMQ

- `RABBITMQ_USERNAME`
- `RABBITMQ_PASSWORD`
- `RABBITMQ_HOST`
- `RABBITMQ_PORT`
- `RABBITMQ_VHOST` (default: `/`)

### Day Change Exchange

- `DAY_CHANGE_EXCHANGE_NAME`
- `DAY_CHANGE_EXCHANGE_KIND`
- `DAY_CHANGE_EXCHANGE_DURABLE`
- `DAY_CHANGE_EXCHANGE_AUTO_DELETE`
- `DAY_CHANGE_EXCHANGE_INTERNAL`
- `DAY_CHANGE_EXCHANGE_NO_WAIT`
- `DAY_CHANGE_EXCHANGE_CONFIRM_NOT_WAIT`

### OpenTelemetry

- `OTEL_EXPORTER_OTLP_ENDPOINT`
- `OTEL_EXPORTER_OTLP_GRPC_PORT`
- `OTEL_EXPORTER_OTLP_HEALTH_PORT`
- `OTEL_EXPORTER_OTLP_INSECURE`

## Build

```
make build
```

## Run

```
RABBITMQ_USERNAME=guest \
RABBITMQ_PASSWORD=guest \
RABBITMQ_HOST=localhost \
RABBITMQ_PORT=5672 \
RABBITMQ_VHOST=/ \
DAY_CHANGE_EXCHANGE_NAME=ex.dayChange \
DAY_CHANGE_EXCHANGE_KIND=direct \
DAY_CHANGE_EXCHANGE_DURABLE=true \
DAY_CHANGE_EXCHANGE_AUTO_DELETE=false \
DAY_CHANGE_EXCHANGE_INTERNAL=false \
DAY_CHANGE_EXCHANGE_NO_WAIT=false \
DAY_CHANGE_EXCHANGE_CONFIRM_NOT_WAIT=false \
OTEL_EXPORTER_OTLP_ENDPOINT=localhost \
OTEL_EXPORTER_OTLP_GRPC_PORT=4317 \
OTEL_EXPORTER_OTLP_HEALTH_PORT=13133 \
OTEL_EXPORTER_OTLP_INSECURE=true \
PROBE_HTTP_ADDRESS=0.0.0.0 \
PROBE_HTTP_PORT=8080 \
GRPC_NETWORK=tcp \
GRPC_ADDRESS=0.0.0.0 \
GRPC_PORT=50051 \
SERVICE_NAME=clock-emulator \
VERSION=dev \
START_TIME=2025-01-01 \
TIME_UNIT=1 \
go run ./internal
```

## Health Endpoints

The service exposes HTTP endpoints for Kubernetes probes:

- `GET /healthz`: calls `ClockService.Now` over gRPC.
- `GET /readyz`: checks RabbitMQ and the OTEL collector (if enabled).

Probe bind is configured via `PROBE_HTTP_ADDRESS` and `PROBE_HTTP_PORT`.

## Tests

Unit and integration tests:

`make test` is available in the `Makefile`.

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
  -e RABBITMQ_USERNAME=guest \
  -e RABBITMQ_PASSWORD=guest \
  -e RABBITMQ_HOST=host.docker.internal \
  -e RABBITMQ_PORT=5672 \
  -e RABBITMQ_VHOST=/ \
  -e DAY_CHANGE_EXCHANGE_NAME=ex.dayChange \
  -e DAY_CHANGE_EXCHANGE_KIND=direct \
  -e DAY_CHANGE_EXCHANGE_DURABLE=true \
  -e DAY_CHANGE_EXCHANGE_AUTO_DELETE=false \
  -e DAY_CHANGE_EXCHANGE_INTERNAL=false \
  -e DAY_CHANGE_EXCHANGE_NO_WAIT=false \
  -e DAY_CHANGE_EXCHANGE_CONFIRM_NOT_WAIT=false \
  -e OTEL_EXPORTER_OTLP_ENDPOINT=host.docker.internal \
  -e OTEL_EXPORTER_OTLP_GRPC_PORT=4317 \
  -e OTEL_EXPORTER_OTLP_HEALTH_PORT=13133 \
  -e OTEL_EXPORTER_OTLP_INSECURE=true \
  -e PROBE_HTTP_ADDRESS=0.0.0.0 \
  -e PROBE_HTTP_PORT=8080 \
  -e GRPC_NETWORK=tcp \
  -e START_TIME=2025-01-01 \
  -e TIME_UNIT=1 \
  -e SERVICE_NAME=clock-emulator \
  -e VERSION=latest \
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
