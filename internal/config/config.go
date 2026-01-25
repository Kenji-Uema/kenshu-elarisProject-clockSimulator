package config

import (
	"log/slog"
	"os"

	"github.com/caarlos0/env/v11"
)

type ClockEmulatorConfig struct {
	StartTime string `env:"START_TIME" envDefault:"2025-01-01"`
	TimeUnit  int    `env:"TIME_UNIT" envDefault:"1"`
}

type GrpcConfig struct {
	Network string `env:"GRPC_NETWORK" envDefault:"tcp"`
	Address string `env:"GRPC_ADDRESS" envDefault:"localhost"`
	Port    int    `env:"GRPC_PORT" envDefault:"50051"`
}

type ProbeConfig struct {
	Address string `env:"HTTP_ADDRESS" envDefault:"0.0.0.0"`
	Port    int    `env:"HTTP_PORT" envDefault:"8080"`
}

type RabbitMqConfig struct {
	Url string `env:"RABBITMQ_URL,required" envDefault:"amqp://guest:guest@localhost:30672"`
}

type DayChangeExchangeConfig struct {
	Name           string `env:"DAY_CHANGE_EXCHANGE_NAME" envDefault:"ex.dayChange"`
	Kind           string `env:"DAY_CHANGE_EXCHANGE_KIND" envDefault:"direct"`
	Durable        bool   `env:"DAY_CHANGE_EXCHANGE_DURABLE" envDefault:"true"`
	AutoDelete     bool   `env:"DAY_CHANGE_EXCHANGE_AUTO_DELETE" envDefault:"false"`
	Internal       bool   `env:"DAY_CHANGE_EXCHANGE_INTERNAL" envDefault:"false"`
	NoWait         bool   `env:"DAY_CHANGE_EXCHANGE_NO_WAIT" envDefault:"false"`
	ConfirmNotWait bool   `env:"DAY_CHANGE_EXCHANGE_CONFIRM_NOT_WAIT" envDefault:"false"`
}

type TelemetryConfig struct {
	Enabled        bool   `env:"OTEL_ENABLED" envDefault:"true"`
	ServiceName    string `env:"OTEL_SERVICE_NAME" envDefault:"clockEmulator"`
	OTLPEndpoint   string `env:"OTEL_EXPORTER_OTLP_ENDPOINT" envDefault:"localhost:31879"`
	OTLPInsecure   bool   `env:"OTEL_EXPORTER_OTLP_INSECURE" envDefault:"true"`
	HealthEndpoint string `env:"OTEL_EXPORTER_OTLP_HEALTH_ENDPOINT" envDefault:"localhost:32019/health"`
}

func LoadConfig[C ClockEmulatorConfig | GrpcConfig | ProbeConfig | RabbitMqConfig | DayChangeExchangeConfig | TelemetryConfig]() C {
	var c C
	if err := env.Parse(&c); err != nil {
		slog.Error("parse env config", "error", err)
		os.Exit(1)
	}

	return c
}
