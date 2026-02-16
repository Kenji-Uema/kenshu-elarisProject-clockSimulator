package config

import (
	"log/slog"

	"github.com/caarlos0/env/v11"
)

type Secret string

func (s Secret) String() string {
	return "REDACTED"
}

type Configs struct {
	AppConfig
	ClockEmulatorConfig
	GrpcConfig
	ProbeConfig
	RabbitMqConfig
	DayChangeExchangeConfig
	TelemetryConfig
}

type AppConfig struct {
	ServiceName string `env:"SERVICE_NAME" required:"true"`
	Version     string `env:"VERSION" required:"true"`
}

type ClockEmulatorConfig struct {
	StartTime string `env:"START_TIME" required:"true"`
	TimeUnit  int    `env:"TIME_UNIT" required:"true"`
}

type GrpcConfig struct {
	Network string `env:"GRPC_NETWORK" required:"true"`
	Address string `env:"GRPC_ADDRESS" required:"true"`
	Port    int    `env:"GRPC_PORT" required:"true"`
}

type ProbeConfig struct {
	Address string `env:"PROBE_HTTP_ADDRESS" required:"true"`
	Port    int    `env:"PROBE_HTTP_PORT" required:"true"`
}

type RabbitMqConfig struct {
	Username Secret `env:"RABBITMQ_USERNAME" required:"true"`
	Password Secret `env:"RABBITMQ_PASSWORD" required:"true"`
	Host     string `env:"RABBITMQ_HOST" required:"true"`
	Port     int    `env:"RABBITMQ_PORT" required:"true"`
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

func LoadConfigs() (Configs, error) {
	var cfg Configs
	if err := env.Parse(&cfg); err != nil {
		return cfg, err
	}

	slog.Info("config loaded", "config", cfg)

	return cfg, nil
}
