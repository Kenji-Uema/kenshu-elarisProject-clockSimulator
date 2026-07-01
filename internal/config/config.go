package config

import (
	"fmt"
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
}

type AppConfig struct {
	Name      NameConfig
	Telemetry TelemetryConfig
	Log       LogConfig
}

type NameConfig struct {
	ServiceName      string `env:"SERVICE_NAME" envDefault:"clockSimulator"`
	Version          string `env:"VERSION" envDefault:"latest"`
	ServiceNamespace string `env:"SERVICE_NAMESPACE" envDefault:"unknown"`
}

type ClockEmulatorConfig struct {
	StartTime string `env:"START_TIME,required"`
	TimeUnit  int    `env:"TIME_UNIT,required"`
}

type GrpcConfig struct {
	Network string `env:"GRPC_NETWORK,required"`
	Address string `env:"GRPC_ADDRESS,required"`
	Port    int    `env:"GRPC_PORT,required"`
}

type ProbeConfig struct {
	Address                    string `env:"PROBE_HTTP_ADDRESS,required"`
	Port                       int    `env:"PROBE_HTTP_PORT,required"`
	ReadHeaderTimeoutInSeconds int    `env:"READ_HEADER_TIMEOUT_IN_SECONDS,required" envDefault:"5"`
	ReadTimeoutInSeconds       int    `env:"READ_TIMEOUT_IN_SECONDS,required" envDefault:"10"`
	WriteTimeoutInSeconds      int    `env:"WRITE_TIMEOUT_IN_SECONDS,required" envDefault:"15"`
	IdleTimeoutInSeconds       int    `env:"IDLE_TIMEOUT_IN_SECONDS,required" envDefault:"60"`
}

type RabbitMqConfig struct {
	Conn      RabbitMqConnConfig
	Exchanges RabbitMqExchangeConfig
}

type RabbitMqConnConfig struct {
	Username Secret `env:"RABBITMQ_USERNAME,required"`
	Password Secret `env:"RABBITMQ_PASSWORD,required"`
	Host     string `env:"RABBITMQ_HOST,required"`
	Port     int    `env:"RABBITMQ_PORT" envDefault:"5672"`
}

type RabbitMqExchangeConfig struct {
	TimeEvent ExchangeConfig `envPrefix:"TIME_EVENT_EXCHANGE_"`
}

type TelemetryConfig struct {
	OTLPEndpoint   string `env:"OTEL_EXPORTER_OTLP_ENDPOINT,required"`
	OTLPGrpcPort   int    `env:"OTEL_EXPORTER_OTLP_GRPC_PORT,required"`
	OTLPHealthPort int    `env:"OTEL_EXPORTER_OTLP_HEALTH_PORT,required"`
	OTLPInsecure   bool   `env:"OTEL_EXPORTER_OTLP_INSECURE,required"`
}

type LogConfig struct {
	Level int `env:"LOG_LEVEL,required" envDefault:"0"`
}

func LoadConfigs() (Configs, error) {
	var cfg Configs
	if err := env.Parse(&cfg); err != nil {
		return cfg, err
	}
	if cfg.RabbitMqConfig.Exchanges.TimeEvent.Name == "" {
		return cfg, fmt.Errorf("missing TIME_EVENT_EXCHANGE_NAME config")
	}

	slog.Info("config loaded", "config", cfg)

	return cfg, nil
}
