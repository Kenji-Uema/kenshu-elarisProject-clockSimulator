package config

import (
	"log/slog"

	"github.com/caarlos0/env/v11"
)

type AppConfig struct {
	ServiceName string `env:"SERVICE_NAME" required:"true"`
	Version     string `env:"VERSION" required:"true"`
}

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
	Username string `env:"RABBITMQ_USERNAME" required:"true"`
	Password string `env:"RABBITMQ_PASSWORD" required:"true"`
	Host     string `env:"RABBITMQ_HOST" required:"true"`
	Port     int    `env:"RABBITMQ_PORT" required:"true"`
	Url      string `env:"RABBITMQ_URL,required" envDefault:""`
}

type DayChangeExchangeConfig struct {
	Name           string `env:"DAY_CHANGE_EXCHANGE_NAME" required:"true"`
	Kind           string `env:"DAY_CHANGE_EXCHANGE_KIND" required:"true"`
	Durable        bool   `env:"DAY_CHANGE_EXCHANGE_DURABLE" required:"true"`
	AutoDelete     bool   `env:"DAY_CHANGE_EXCHANGE_AUTO_DELETE" required:"true"`
	Internal       bool   `env:"DAY_CHANGE_EXCHANGE_INTERNAL" required:"true"`
	NoWait         bool   `env:"DAY_CHANGE_EXCHANGE_NO_WAIT" required:"true"`
	ConfirmNotWait bool   `env:"DAY_CHANGE_EXCHANGE_CONFIRM_NOT_WAIT" required:"true"`
}

type TelemetryConfig struct {
	OTLPEndpoint   string `env:"OTEL_EXPORTER_OTLP_ENDPOINT" required:"true"`
	OTLPGrpcPort   int    `env:"OTEL_EXPORTER_OTLP_GRPC_PORT" required:"true"`
	OTLPHealthPort int    `env:"OTEL_EXPORTER_OTLP_HEALTH_PORT" required:"true"`
	OTLPInsecure   bool   `env:"OTEL_EXPORTER_OTLP_INSECURE" required:"true"`
}

func LoadConfig[C AppConfig | ClockEmulatorConfig | GrpcConfig |
	ProbeConfig | RabbitMqConfig | DayChangeExchangeConfig | TelemetryConfig]() (C, error) {
	var c C
	if err := env.Parse(&c); err != nil {
		slog.Error("parse env config", "error", err)
		return c, err
	}

	return c, nil
}
