package config

import "fmt"

// Config stores application configuration.
type Config struct {
	App    AppConfig
	Log    LogConfig
	Server ServerConfig
}

type AppConfig struct {
	Name  string
	Env   string
	Debug bool
}

type LogConfig struct {
	Level  string
	Format string
}

type ServerConfig struct {
	Host string
	Port int
}

// Address returns the server listen address.
func (s ServerConfig) Address() string {
	return fmt.Sprintf("%s:%d", s.Host, s.Port)
}

// InitLoadConfig returns a minimal default config.
func InitLoadConfig() *Config {
	return &Config{
		App: AppConfig{
			Name:  "gin-layered-skeleton",
			Env:   "local",
			Debug: true,
		},
		Log: LogConfig{
			Level:  "info",
			Format: "json",
		},
		Server: ServerConfig{
			Host: "0.0.0.0",
			Port: 8080,
		},
	}
}
