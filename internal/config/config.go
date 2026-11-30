package config

import (
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Listen     ListenConfig
	Postgresql PostgresConfig
	Deribit    DeribitConfig
}

type ListenConfig struct {
	Port string `env:"LISTEN_PORT" env-default:"8080"`
}

func (l ListenConfig) Addr() string {
	return ":" + l.Port
}

type PostgresConfig struct {
	Host     string `env:"PSQL_HOST" env-required:"true"`
	Port     string `env:"PSQL_PORT" env-required:"true"`
	Database string `env:"PSQL_NAME" env-required:"true"`
	Username string `env:"PSQL_USER" env-required:"true"`
	Password string `env:"PSQL_PASSWORD" env-required:"true"`
}

func (p PostgresConfig) DSN() string {
	return fmt.Sprintf("postgresql://%s:%s@%s:%s/%s?sslmode=disable",
		p.Username, p.Password, p.Host, p.Port, p.Database)
}

type DeribitConfig struct {
	BaseURL        string        `env:"DERIBIT_BASE_URL" env-default:"https://deribit.com"`
	Tickers        []string      `env:"DERIBIT_TICKERS" env-default:"btc_usd,eth_usd"`
	PollInterval   time.Duration `env:"DERIBIT_POLL_INTERVAL" env-default:"1m"`
	RequestTimeout time.Duration `env:"DERIBIT_REQUEST_TIMEOUT" env-default:"10s"`
}

func MustLoad(path string) *Config {
	var cfg Config

	if path != "" {
		if _, err := os.Stat(path); err == nil {
			log.Printf("Reading config from file %s...", path)
			if err := cleanenv.ReadConfig(path, &cfg); err != nil {
				log.Fatalf("Config error: %v", err)
			}
			log.Println("Config loaded successfully from file")
			return &cfg
		} else if !errors.Is(err, os.ErrNotExist) {
			log.Fatalf("Config file check error: %v", err)
		}
	}

	log.Println("Reading config from environment variables...")
	if err := cleanenv.ReadEnv(&cfg); err != nil {
		log.Fatalf("Config error: %v", err)
	}

	log.Println("Config loaded successfully from environment")
	return &cfg
}
