package config

import (
	"log"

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

type RabbitMqConfig struct {
	Url string `env:"RABBITMQ_URL,required" envDefault:"amqp://guest:guest@localhost:32190"`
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

func LoadConfig[C ClockEmulatorConfig | GrpcConfig | RabbitMqConfig | DayChangeExchangeConfig]() C {
	var c C
	if err := env.Parse(&c); err != nil {
		log.Fatal(err)
	}

	return c
}
