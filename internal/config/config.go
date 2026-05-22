package config

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	App   AppConfig   `yaml:"app"`
	Log   LogConfig   `yaml:"log"`
	MySQL MySQLConfig `yaml:"mysql"`
	Redis RedisConfig `yaml:"redis"`
	JWT   JWTConfig   `yaml:"jwt"`
}

type AppConfig struct {
	Name            string        `yaml:"name"`
	Env             string        `yaml:"env"`
	Port            string        `yaml:"port"`
	ReadTimeout     time.Duration `yaml:"read_timeout"`
	WriteTimeout    time.Duration `yaml:"write_timeout"`
	ShutdownTimeout time.Duration `yaml:"shutdown_timeout"`
}

type LogConfig struct {
	Level      string `yaml:"level"`
	Format     string `yaml:"format"`
	Output     string `yaml:"output"`
	File       string `yaml:"file"`
	MaxSize    int    `yaml:"max_size"`
	MaxBackups int    `yaml:"max_backups"`
	MaxAge     int    `yaml:"max_age"`
	Compress   bool   `yaml:"compress"`
}

type MySQLConfig struct {
	DSN             string        `yaml:"dsn"`
	MaxIdleConns    int           `yaml:"max_idle_conns"`
	MaxOpenConns    int           `yaml:"max_open_conns"`
	ConnMaxLifetime time.Duration `yaml:"conn_max_lifetime"`
}

type RedisConfig struct {
	Addr     string `yaml:"addr"`
	Password string `yaml:"password"`
	DB       int    `yaml:"db"`
}

type JWTConfig struct {
	Secret           string        `yaml:"secret"`
	Issuer           string        `yaml:"issuer"`
	AccessExpiresIn  time.Duration `yaml:"access_expires_in"`
	RefreshExpiresIn time.Duration `yaml:"refresh_expires_in"`
}

type rawConfig struct {
	App struct {
		Name            string `yaml:"name"`
		Env             string `yaml:"env"`
		Port            string `yaml:"port"`
		ReadTimeout     string `yaml:"read_timeout"`
		WriteTimeout    string `yaml:"write_timeout"`
		ShutdownTimeout string `yaml:"shutdown_timeout"`
	} `yaml:"app"`
	Log struct {
		Level      string `yaml:"level"`
		Format     string `yaml:"format"`
		Output     string `yaml:"output"`
		File       string `yaml:"file"`
		MaxSize    int    `yaml:"max_size"`
		MaxBackups int    `yaml:"max_backups"`
		MaxAge     int    `yaml:"max_age"`
		Compress   bool   `yaml:"compress"`
	} `yaml:"log"`
	MySQL struct {
		DSN             string `yaml:"dsn"`
		MaxIdleConns    int    `yaml:"max_idle_conns"`
		MaxOpenConns    int    `yaml:"max_open_conns"`
		ConnMaxLifetime string `yaml:"conn_max_lifetime"`
	} `yaml:"mysql"`
	Redis struct {
		Addr     string `yaml:"addr"`
		Password string `yaml:"password"`
		DB       int    `yaml:"db"`
	} `yaml:"redis"`
	JWT struct {
		Secret           string `yaml:"secret"`
		Issuer           string `yaml:"issuer"`
		ExpiresIn        string `yaml:"expires_in"`
		AccessExpiresIn  string `yaml:"access_expires_in"`
		RefreshExpiresIn string `yaml:"refresh_expires_in"`
	} `yaml:"jwt"`
}

func Load() (*Config, error) {
	path := os.Getenv("CONFIG_FILE")
	if path == "" {
		path = "configs/config.example.yaml"
	}

	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config file %q: %w", path, err)
	}

	var raw rawConfig
	if err := yaml.Unmarshal(content, &raw); err != nil {
		return nil, fmt.Errorf("parse config file %q: %w", path, err)
	}

	cfg := &Config{
		App: AppConfig{
			Name:            defaultString(raw.App.Name, "radius"),
			Env:             defaultString(raw.App.Env, "local"),
			Port:            defaultString(raw.App.Port, "8080"),
			ReadTimeout:     parseDuration(raw.App.ReadTimeout, 10*time.Second),
			WriteTimeout:    parseDuration(raw.App.WriteTimeout, 10*time.Second),
			ShutdownTimeout: parseDuration(raw.App.ShutdownTimeout, 10*time.Second),
		},
		Log: LogConfig{
			Level:      defaultString(raw.Log.Level, "info"),
			Format:     defaultString(raw.Log.Format, "json"),
			Output:     defaultString(raw.Log.Output, "stdout"),
			File:       raw.Log.File,
			MaxSize:    defaultPositiveInt(raw.Log.MaxSize, 100),
			MaxBackups: defaultPositiveInt(raw.Log.MaxBackups, 7),
			MaxAge:     defaultPositiveInt(raw.Log.MaxAge, 30),
			Compress:   raw.Log.Compress,
		},
		MySQL: MySQLConfig{
			DSN:             raw.MySQL.DSN,
			MaxIdleConns:    defaultPositiveInt(raw.MySQL.MaxIdleConns, 10),
			MaxOpenConns:    defaultPositiveInt(raw.MySQL.MaxOpenConns, 100),
			ConnMaxLifetime: parseDuration(raw.MySQL.ConnMaxLifetime, time.Hour),
		},
		Redis: RedisConfig{
			Addr:     defaultString(raw.Redis.Addr, "127.0.0.1:6379"),
			Password: raw.Redis.Password,
			DB:       raw.Redis.DB,
		},
		JWT: JWTConfig{
			Secret:           raw.JWT.Secret,
			Issuer:           defaultString(raw.JWT.Issuer, "radius"),
			AccessExpiresIn:  parseDuration(raw.JWT.AccessExpiresIn, 7*24*time.Hour),
			RefreshExpiresIn: parseDuration(raw.JWT.RefreshExpiresIn, 30*24*time.Hour),
		},
	}

	if cfg.MySQL.DSN == "" {
		return nil, fmt.Errorf("mysql.dsn is required")
	}
	if cfg.JWT.Secret == "" {
		return nil, fmt.Errorf("jwt.secret is required")
	}
	return cfg, nil
}

func defaultString(value string, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

func defaultPositiveInt(value int, fallback int) int {
	if value <= 0 {
		return fallback
	}
	return value
}

func parseDuration(value string, fallback time.Duration) time.Duration {
	if value == "" {
		return fallback
	}
	duration, err := time.ParseDuration(value)
	if err != nil {
		return fallback
	}
	return duration
}
