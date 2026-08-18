package config

import (
	"os"
	"time"

	"log"

	"github.com/joho/godotenv"
)

type Config struct {
	Addr              string
	ReadTimeout       time.Duration
	WriteTimeout      time.Duration
	ReadHeaderTimeout time.Duration
	IdleTimeout       time.Duration
}

func New() (Config, error) {
	config := Config{}

	if err := godotenv.Load(); err != nil {
		return config, err
	}

	config.Addr = os.Getenv("SERVER_HOST") + ":" + os.Getenv("SERVER_PORT")
	if err := timeEnv(&config.ReadTimeout, "SERVER_READ_TIMEOUT"); err != nil {
		return config, nil
	}

	if err := timeEnv(&config.ReadHeaderTimeout, "SERVER_READ_HEADER_TIMEOUT"); err != nil {
		return config, nil
	}

	if err := timeEnv(&config.WriteTimeout, "SERVER_WRITE_TIMEOUT"); err != nil {
		return config, nil
	}

	if err := timeEnv(&config.IdleTimeout, "SERVER_IDLE_TIMEOUT"); err != nil {
		return config, nil
	}

	logger := log.Default()
	logger.Print(config)

	return config, nil
}

func timeEnv(dst *time.Duration, envKey string) error {
	dur, err := time.ParseDuration(os.Getenv(envKey))
	if err != nil {
		return err
	}

	*dst = dur
	return nil
}
