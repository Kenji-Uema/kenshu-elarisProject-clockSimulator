# Clock Simulator

Provides the simulated platform clock and emits time-change events for the rest of the system.

## Main Docs

See the main project documentation: <https://kenji-uema.github.io/kenshu-elarisProject-docs/>

## What It Does

- exposes the current simulated time over gRPC
- publishes hour-change and day-change events to RabbitMQ

## Interfaces

- gRPC clock service
- RabbitMQ time-event exchange

## Calling `Now` Over gRPC

The gRPC service is defined in `api/proto/clock/nowService.proto`:

- service: `clock.ClockService`
- method: `Now`
- full RPC name: `/clock.ClockService/Now`
- request type: `google.protobuf.Empty`
- response type: `event.TimeEvent`

This server does not enable gRPC reflection, so tools such as `grpcurl` must be given the local proto files.

The process initializes RabbitMQ before the gRPC server starts, so make sure the configured broker is reachable first.

Start the service:

```sh
START_TIME=2025-01-01T00:00:00Z \
TIME_UNIT=1 \
GRPC_NETWORK=tcp \
GRPC_ADDRESS=0.0.0.0 \
GRPC_PORT=50051 \
PROBE_HTTP_ADDRESS=0.0.0.0 \
PROBE_HTTP_PORT=8080 \
RABBITMQ_USERNAME=guest \
RABBITMQ_PASSWORD=guest \
RABBITMQ_HOST=localhost \
TIME_EVENT_EXCHANGE_NAME=ex.time.event \
TIME_EVENT_EXCHANGE_KIND=fanout \
OTEL_EXPORTER_OTLP_ENDPOINT=localhost \
OTEL_EXPORTER_OTLP_GRPC_PORT=4317 \
OTEL_EXPORTER_OTLP_HEALTH_PORT=13133 \
OTEL_EXPORTER_OTLP_INSECURE=true \
go run ./internal
```

Call `Now` with `grpcurl`:

```sh
grpcurl \
  -plaintext \
  -import-path api/proto \
  -proto clock/nowService.proto \
  -proto event/time_event.proto \
  -d '{}' \
  localhost:50051 \
  clock.ClockService/Now
```

Expected response shape:

```json
{
  "time": "2025-01-01T00:00:01Z"
}
```

## RabbitMQ Time Events

On startup, the service declares the exchange configured by `TIME_EVENT_EXCHANGE_*` and publishes protobuf messages to it.

Exchange behavior:

- exchange name: `TIME_EVENT_EXCHANGE_NAME`
- exchange kind: `TIME_EVENT_EXCHANGE_KIND`
- default exchange flags: durable `true`, auto-delete `false`, internal `false`, no-wait `false`
- message content type: `application/protobuf`
- delivery mode: persistent

Published event types:

- hour change: sent when the simulated clock crosses into a new hour
- day change: sent when the simulated clock crosses into a new day

Routing keys:

- hour change: `time.event.hour`
- day change: `time.event.day`

Payload schema:

- protobuf message: `event.TimeEvent`
- proto file: `api/proto/event/time_event.proto`
- field: `time` (`google.protobuf.Timestamp`)
- timestamp is published in UTC

Payload example:

```json
{
  "time": "2025-01-02T00:00:00Z"
}
```

Consumer binding examples:

```sh
# receive only day-change events on a direct or topic exchange
bind queue to TIME_EVENT_EXCHANGE_NAME with routing key time.event.day

# receive only hour-change events on a direct or topic exchange
bind queue to TIME_EVENT_EXCHANGE_NAME with routing key time.event.hour

# if the exchange is fanout, routing keys are ignored and every bound queue receives both event types
```

## Local Commands

```sh
go run ./internal
go build ./internal
make test
make generate
make docker-build
```

### Integration Tests With Colima

The integration tests use Testcontainers to start RabbitMQ. When Docker is provided by Colima, the Docker CLI can use the active `colima` context, but Testcontainers also needs the Docker socket in environment variables.

```sh
export DOCKER_HOST="unix://$HOME/.colima/default/docker.sock"
export TESTCONTAINERS_DOCKER_SOCKET_OVERRIDE="/var/run/docker.sock"

go test ./internal -run TestMain_Integration -count=1 -v
```

`DOCKER_HOST` is the socket used by the Go test process on macOS. `TESTCONTAINERS_DOCKER_SOCKET_OVERRIDE` is the socket path mounted into Testcontainers' helper container inside the Colima VM.

## Minimum Env To Start

Optional vars with defaults, such as `SERVICE_NAME`, `VERSION`, and `LOG_LEVEL`, are omitted here.

```sh
START_TIME=2025-01-01
TIME_UNIT=1

GRPC_NETWORK=tcp
GRPC_ADDRESS=0.0.0.0
GRPC_PORT=50051

PROBE_HTTP_ADDRESS=0.0.0.0
PROBE_HTTP_PORT=8080

RABBITMQ_USERNAME=<rabbit user>
RABBITMQ_PASSWORD=<rabbit password>
RABBITMQ_HOST=<rabbit host>

TIME_EVENT_EXCHANGE_NAME=ex.time.event
TIME_EVENT_EXCHANGE_KIND=fanout

OTEL_EXPORTER_OTLP_ENDPOINT=<otel host>
OTEL_EXPORTER_OTLP_GRPC_PORT=4317
OTEL_EXPORTER_OTLP_HEALTH_PORT=13133
OTEL_EXPORTER_OTLP_INSECURE=true
```

## Configuration

Configuration is environment-driven. Start with:

- `internal/config/config.go`
- `internal/config/rabbitmq_config.go`

Important groups:

- simulated time: `START_TIME`, `TIME_UNIT`
- gRPC: `GRPC_*`
- probes: `PROBE_HTTP_*`
- RabbitMQ: `RABBITMQ_*`, `TIME_EVENT_*`
- telemetry: `OTEL_EXPORTER_OTLP_*`

## Key Files

- `internal/main.go`
- `internal/app/clock_emulator.go`
- `internal/app/day_change_routine.go`
- `api/`
