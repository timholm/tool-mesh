package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"time"
)

// Config holds all runtime configuration for tool-mesh.
type Config struct {
	Server  ServerConfig  `json:"server"`
	Storage StorageConfig `json:"storage"`
	Cache   CacheConfig   `json:"cache"`
	Routing RoutingConfig `json:"routing"`
	Log     LogConfig     `json:"log"`
}

// ServerConfig controls the API server settings.
type ServerConfig struct {
	Host         string        `json:"host"`
	Port         int           `json:"port"`
	GRPCPort     int           `json:"grpc_port"`
	ReadTimeout  time.Duration `json:"read_timeout"`
	WriteTimeout time.Duration `json:"write_timeout"`
	TLSEnabled   bool          `json:"tls_enabled"`
	TLSCert      string        `json:"tls_cert"`
	TLSKey       string        `json:"tls_key"`
}

// StorageConfig controls persistent storage.
type StorageConfig struct {
	Path string `json:"path"`
	Type string `json:"type"` // "json" or "sqlite"
}

// CacheConfig controls tool schema caching.
type CacheConfig struct {
	TTL      time.Duration `json:"ttl"`
	MaxItems int           `json:"max_items"`
}

// RoutingConfig controls routing and rate-limiting behaviour.
type RoutingConfig struct {
	Strategy         string  `json:"strategy"`
	MaxRetries       int     `json:"max_retries"`
	RetryDelay       time.Duration `json:"retry_delay"`
	GlobalRateLimit  int     `json:"global_rate_limit"`  // requests/second
	ToolRateLimit    int     `json:"tool_rate_limit"`    // requests/second per tool
	TimeoutSeconds   int     `json:"timeout_seconds"`
}

// LogConfig controls logging.
type LogConfig struct {
	Level  string `json:"level"` // debug, info, warn, error
	Format string `json:"format"` // json, text
}

// Default returns a Config with sensible defaults.
func Default() *Config {
	return &Config{
		Server: ServerConfig{
			Host:         "0.0.0.0",
			Port:         8080,
			GRPCPort:     9090,
			ReadTimeout:  30 * time.Second,
			WriteTimeout: 30 * time.Second,
		},
		Storage: StorageConfig{
			Path: "tool-mesh.db",
			Type: "json",
		},
		Cache: CacheConfig{
			TTL:      5 * time.Minute,
			MaxItems: 1000,
		},
		Routing: RoutingConfig{
			Strategy:        "round_robin",
			MaxRetries:      3,
			RetryDelay:      500 * time.Millisecond,
			GlobalRateLimit: 1000,
			ToolRateLimit:   100,
			TimeoutSeconds:  30,
		},
		Log: LogConfig{
			Level:  "info",
			Format: "json",
		},
	}
}

// LoadFromFile reads a JSON config file, falling back to defaults for missing fields.
func LoadFromFile(path string) (*Config, error) {
	cfg := Default()

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return nil, fmt.Errorf("reading config file %q: %w", path, err)
	}

	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parsing config file %q: %w", path, err)
	}

	return cfg, nil
}

// LoadFromEnv overlays environment variables onto cfg.
// Environment variable names follow the pattern TOOLMESH_<SECTION>_<FIELD>.
func LoadFromEnv(cfg *Config) {
	if v := os.Getenv("TOOLMESH_SERVER_HOST"); v != "" {
		cfg.Server.Host = v
	}
	if v := os.Getenv("TOOLMESH_SERVER_PORT"); v != "" {
		if p, err := strconv.Atoi(v); err == nil {
			cfg.Server.Port = p
		}
	}
	if v := os.Getenv("TOOLMESH_SERVER_GRPC_PORT"); v != "" {
		if p, err := strconv.Atoi(v); err == nil {
			cfg.Server.GRPCPort = p
		}
	}
	if v := os.Getenv("TOOLMESH_STORAGE_PATH"); v != "" {
		cfg.Storage.Path = v
	}
	if v := os.Getenv("TOOLMESH_STORAGE_TYPE"); v != "" {
		cfg.Storage.Type = v
	}
	if v := os.Getenv("TOOLMESH_LOG_LEVEL"); v != "" {
		cfg.Log.Level = v
	}
	if v := os.Getenv("TOOLMESH_LOG_FORMAT"); v != "" {
		cfg.Log.Format = v
	}
	if v := os.Getenv("TOOLMESH_ROUTING_STRATEGY"); v != "" {
		cfg.Routing.Strategy = v
	}
	if v := os.Getenv("TOOLMESH_ROUTING_RATE_LIMIT"); v != "" {
		if r, err := strconv.Atoi(v); err == nil {
			cfg.Routing.GlobalRateLimit = r
		}
	}
}

// Load is the primary config loading function: file, then env overlay.
func Load(path string) (*Config, error) {
	cfg, err := LoadFromFile(path)
	if err != nil {
		return nil, err
	}
	LoadFromEnv(cfg)
	return cfg, nil
}

// Addr returns the host:port string for the REST server.
func (c *Config) Addr() string {
	return fmt.Sprintf("%s:%d", c.Server.Host, c.Server.Port)
}

// GRPCAddr returns the host:port string for the gRPC server.
func (c *Config) GRPCAddr() string {
	return fmt.Sprintf("%s:%d", c.Server.Host, c.Server.GRPCPort)
}
