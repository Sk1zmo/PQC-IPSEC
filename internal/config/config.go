package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	AppName             string
	Env                 string
	HTTPPort            string
	ReadTimeout         time.Duration
	WriteTimeout        time.Duration
	PostgresURL         string
	RedisAddr           string
	RedisPassword       string
	RedisDB             int
	JWTSecret           string
	JWTIssuer           string
	JWTTTL              time.Duration
	SimulationMode      bool
	SimulationNodes     int
	SimulationTick      time.Duration
	RequireAuth         bool
	PrometheusPath      string
	OpenTelemetryEnable bool
}

func Load() Config {
	cfg := Config{
		AppName:             getEnv("APP_NAME", "pqc-security-platform"),
		Env:                 getEnv("APP_ENV", "dev"),
		HTTPPort:            getEnv("HTTP_PORT", "8080"),
		ReadTimeout:         getEnvDuration("HTTP_READ_TIMEOUT", 10*time.Second),
		WriteTimeout:        getEnvDuration("HTTP_WRITE_TIMEOUT", 15*time.Second),
		PostgresURL:         getEnv("POSTGRES_URL", "postgres://postgres:postgres@localhost:5432/pqc_platform?sslmode=disable"),
		RedisAddr:           getEnv("REDIS_ADDR", "localhost:6379"),
		RedisPassword:       getEnv("REDIS_PASSWORD", ""),
		RedisDB:             getEnvInt("REDIS_DB", 0),
		JWTSecret:           getEnv("JWT_SECRET", "change-me-for-production"),
		JWTIssuer:           getEnv("JWT_ISSUER", "pqc-platform"),
		JWTTTL:              getEnvDuration("JWT_TTL", 12*time.Hour),
		SimulationMode:      getEnvBool("SIMULATION_MODE", true),
		SimulationNodes:     getEnvInt("SIMULATION_NODES", 10000),
		SimulationTick:      getEnvDuration("SIMULATION_TICK", 1*time.Second),
		RequireAuth:         getEnvBool("REQUIRE_AUTH", true),
		PrometheusPath:      getEnv("PROMETHEUS_PATH", "/prometheus"),
		OpenTelemetryEnable: getEnvBool("OTEL_ENABLED", true),
	}

	if cfg.SimulationNodes < 100 {
		cfg.SimulationNodes = 100
	}
	if cfg.SimulationTick < 500*time.Millisecond {
		cfg.SimulationTick = 500 * time.Millisecond
	}

	return cfg
}

func (c Config) Address() string {
	return fmt.Sprintf(":%s", c.HTTPPort)
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if val, ok := os.LookupEnv(key); ok {
		parsed, err := strconv.Atoi(val)
		if err == nil {
			return parsed
		}
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	if val, ok := os.LookupEnv(key); ok {
		parsed, err := strconv.ParseBool(val)
		if err == nil {
			return parsed
		}
	}
	return fallback
}

func getEnvDuration(key string, fallback time.Duration) time.Duration {
	if val, ok := os.LookupEnv(key); ok {
		parsed, err := time.ParseDuration(val)
		if err == nil {
			return parsed
		}
	}
	return fallback
}
