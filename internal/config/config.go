package config

import (
	"os"
	"errors"
)

type Config struct {
	Port 		string
	DatabaseURL	string
	LogLevel	string
}

func Load() (*Config, error) {
	p := os.Getenv("PORT")
	if p == "" {
		cfg := &Config{}
		return cfg, errors.New("PORT value empty when reading from envVars")
	}

	dbUrl := os.Getenv("DATABASE_URL")
	if dbUrl == "" {
		cfg := &Config{}
		return cfg, errors.New("DATABASE_URL value empty when reading from envVars")
	}
	logLev := os.Getenv("LOG_LEVEL")
	if logLev == "" {
		cfg := &Config{}
		return cfg, errors.New("LOG_LEVEL value empty when reading from envVars")
	}


	cfg := &Config{
		Port: p,
		DatabaseURL: dbUrl,
		LogLevel: logLev,
	}
	return cfg, nil
}

func (c *Config) Validate() error {
    if c.Port == "" {
        return errors.New("port must not be empty")
    }

    if c.DatabaseURL == "" {
        return errors.New("database URL must not be empty")
    }

    switch c.LogLevel {
    case "debug", "info", "warn", "error":
        // ok
    default:
        return errors.New("invalid log level")
    }

    return nil
}

