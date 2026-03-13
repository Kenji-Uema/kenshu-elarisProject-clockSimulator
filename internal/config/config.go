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
	TimeEventExchangeConfig
	LegacyDayChangeExchangeConfig
	TelemetryConfig
	LogConfig
}

type AppConfig struct {
	ServiceName string `env:"SERVICE_NAME"`
	Version     string `env:"VERSION"`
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
	Address string `env:"PROBE_HTTP_ADDRESS,required"`
	Port    int    `env:"PROBE_HTTP_PORT,required"`
}

type RabbitMqConfig struct {
	Username Secret `env:"RABBITMQ_USERNAME,required"`
	Password Secret `env:"RABBITMQ_PASSWORD,required"`
	Host     string `env:"RABBITMQ_HOST,required"`
	Port     int    `env:"RABBITMQ_PORT,required"`
	VHost    string `env:"RABBITMQ_VHOST" envDefault:"/"`
}

type TimeEventExchangeConfig struct {
	Name       string `env:"TIME_EVENT_EXCHANGE_NAME"`
	Kind       string `env:"TIME_EVENT_EXCHANGE_KIND"`
	Durable    bool   `env:"TIME_EVENT_EXCHANGE_DURABLE"`
	AutoDelete bool   `env:"TIME_EVENT_EXCHANGE_AUTO_DELETE"`
	Internal   bool   `env:"TIME_EVENT_EXCHANGE_INTERNAL"`
	NoWait     bool   `env:"TIME_EVENT_EXCHANGE_NO_WAIT"`
}

type LegacyDayChangeExchangeConfig struct {
	Name           string `env:"DAY_CHANGE_EXCHANGE_NAME"`
	Kind           string `env:"DAY_CHANGE_EXCHANGE_KIND"`
	Durable        bool   `env:"DAY_CHANGE_EXCHANGE_DURABLE"`
	AutoDelete     bool   `env:"DAY_CHANGE_EXCHANGE_AUTO_DELETE"`
	Internal       bool   `env:"DAY_CHANGE_EXCHANGE_INTERNAL"`
	NoWait         bool   `env:"DAY_CHANGE_EXCHANGE_NO_WAIT"`
	ConfirmNotWait bool   `env:"DAY_CHANGE_EXCHANGE_CONFIRM_NOT_WAIT"`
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
	if cfg.TimeEventExchangeConfig.Name == "" {
		cfg.TimeEventExchangeConfig = TimeEventExchangeConfig{
			Name:       cfg.LegacyDayChangeExchangeConfig.Name,
			Kind:       cfg.LegacyDayChangeExchangeConfig.Kind,
			Durable:    cfg.LegacyDayChangeExchangeConfig.Durable,
			AutoDelete: cfg.LegacyDayChangeExchangeConfig.AutoDelete,
			Internal:   cfg.LegacyDayChangeExchangeConfig.Internal,
			NoWait:     cfg.LegacyDayChangeExchangeConfig.NoWait,
		}
	}
	if cfg.TimeEventExchangeConfig.Name == "" || cfg.TimeEventExchangeConfig.Kind == "" {
		return cfg, fmt.Errorf("missing TIME_EVENT_EXCHANGE_* config (or legacy DAY_CHANGE_EXCHANGE_* fallback)")
	}

	slog.Info("config loaded", "config", cfg)

	return cfg, nil
}
