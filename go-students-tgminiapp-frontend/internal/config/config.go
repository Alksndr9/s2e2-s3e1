package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Env string `yaml:"env"         env-required:"true"`

	*PG `yaml:"pg"          env-required:"true"`
}

type PG struct {
	Host     string `env:"PG_HOST,required"`
	Port     string `env:"PG_PORT,required"`
	User     string `env:"PG_USER,required"`
	Password string `env:"PG_PASSWORD,required"`
	Database string `env:"PG_DATABASE,required"`
}

func MustLoad() (*Config, error) {
	err := godotenv.Load()
	if err != nil {
		return nil, err
	}

	cfg := &Config{
		Env: os.Getenv("ENV"),
		PG: &PG{
			Host:     os.Getenv("PG_HOST"),
			Port:     os.Getenv("PG_PORT"),
			User:     os.Getenv("PG_USER"),
			Password: os.Getenv("PG_PASSWORD"),
			Database: os.Getenv("PG_DATABASE"),
		},
	}

	return cfg, err
}
