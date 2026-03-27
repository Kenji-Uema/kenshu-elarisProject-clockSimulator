# clockSimulator

Simulates platform time and publishes time events for the rest of the system.

## Responsibilities

- expose current simulated time over gRPC
- publish hour and day change events through RabbitMQ
- provide HTTP health and readiness probes

## Interfaces

- gRPC: clock service
- RabbitMQ: time event exchange
- HTTP: `/healthz`, `/readyz`

## Run

```sh
go run ./internal
```

## Build and test

```sh
make build
make test
make docker-build
```

## Configuration

Configuration is environment-driven. See:

- `internal/config/config.go`
- `internal/config/rabbitmq_config.go`

Important families:

- simulated time: `START_TIME`, `TIME_UNIT`
- gRPC: `GRPC_*`
- probes: `PROBE_HTTP_*`
- RabbitMQ: `RABBITMQ_*`, `TIME_EVENT_EXCHANGE_*`
- telemetry: `OTEL_EXPORTER_OTLP_*`

## Entry points

- `internal/main.go`
- `internal/app/clock_emulator.go`
- `internal/app/day_change_routine.go`
