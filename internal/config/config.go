package config

import (
	"errors"
	"flag"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

const defaultConfigPath = "config.yaml"
const defaultListenAddr = ":40461"

type yamlConfig struct {
	DatabaseURL      string `yaml:"database_url"`
	ListenAddr       string `yaml:"listen_addr"`
	PublicAPIBaseURL string `yaml:"public_api_base_url"`
}

type Config struct {
	DatabaseURL      string
	ListenAddr       string
	PublicAPIBaseURL string
	MigrationsDir    string
}

func Load() (Config, error) {
	configPathFlag := flag.String("config", envOrDefault("GO_SERVER_TEMPLATE_CONFIG", defaultConfigPath), "YAML config file path")
	flag.Parse()

	data, err := os.ReadFile(*configPathFlag)
	if err != nil {
		if os.IsNotExist(err) {
			return Config{}, errors.New("config file is required: " + *configPathFlag)
		}
		return Config{}, errors.New("failed to read config file: " + err.Error())
	}

	var yc yamlConfig
	if err := yaml.Unmarshal(data, &yc); err != nil {
		return Config{}, errors.New("failed to parse config file: " + err.Error())
	}

	cfg := Config{
		DatabaseURL:      yc.DatabaseURL,
		ListenAddr:       yc.ListenAddr,
		PublicAPIBaseURL: yc.PublicAPIBaseURL,
		MigrationsDir:    resolveMigrationsDir(),
	}

	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("database url is required")
	}
	if cfg.ListenAddr == "" {
		cfg.ListenAddr = defaultListenAddr
	}

	return cfg, nil
}

func resolveMigrationsDir() string {
	candidates := []string{
		filepath.Clean(filepath.Join(".", "sql")),
		filepath.Clean(filepath.Join("..", "..", "sql")),
	}

	for _, candidate := range candidates {
		if stat, err := os.Stat(candidate); err == nil && stat.IsDir() {
			return candidate
		}
	}

	return candidates[0]
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
