package config

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Targets  []Targets `yaml:"targets"`
	Schedule string    `yaml:"schedule"`
	Storage  Storage   `yaml:"storage"`
	Stages   Stages    `yaml:"stages"`
	Notify   Notify    `yaml:"notify"`
}

type Targets struct {
	Domain  string   `yaml:"domain"`
	Exclude []string `yaml: "exclude"`
}

type Storage struct {
	Driver string `yaml:"driver"`
	Path   string `yaml:"path"`
}

type SubdomainsConfig struct {
	Enabled       bool          `yaml:"enabled"`
	Timeout       time.Duration `yaml:"timeout"`
	Threads       int           `yaml:"threads"`
	SourceTimeout time.Duration `yaml:"source_timeout"`
}

type ResolveConfig struct {
	Enabled   bool     `yaml:"enabled"`
	Resolvers []string `yaml:"resolvers"`
	Threads   int      `yaml:"threads"`
	Retries   int      `yaml:"retries"`
}

type Stages struct {
	Subdomains SubdomainsConfig `yaml:"subdomains"`

	Resolve ResolveConfig `yaml:"resolve"`

	Ports struct {
		Enabled  bool `yaml:"enabled"`
		TopPorts int  `yaml:"top_ports"`
		Rate     int  `yaml:"rate"`
	} `yaml:"ports"`

	HTTP struct {
		Enabled bool          `yaml:"enabled"`
		Threads int           `yaml:"threads"`
		Timeout time.Duration `yaml:"timeout"`
	} `yaml:"http"`
}

type Notify struct {
	Telegram struct {
		Enabled bool   `yaml:"enabled"`
		Token   string `yaml:"token"`
		ChatID  string `yaml:"chat_id"`
	} `yaml:"telegram"`

	OnChanges []string `yaml:"on_changes"`
}

func defaultConfig() Config {
	var cfg Config
	cfg.Storage.Driver = "sqlite"
	cfg.Storage.Path = "./data/easm.db"

	cfg.Stages.Subdomains.Timeout = 5 * time.Minute
	cfg.Stages.Subdomains.Threads = 10
	cfg.Stages.Subdomains.SourceTimeout = 30 * time.Second

	cfg.Stages.Resolve.Resolvers = []string{"1.1.1.1", "8.8.8.8"}
	cfg.Stages.Resolve.Threads = 50
	cfg.Stages.Resolve.Retries = 2

	cfg.Stages.Ports.TopPorts = 100
	cfg.Stages.Ports.Rate = 500

	cfg.Stages.HTTP.Threads = 50
	cfg.Stages.HTTP.Timeout = 10 * time.Second

	cfg.Notify.OnChanges = []string{"new", "modified"}
	return cfg
}

func validate(cfg *Config) error {
	if len(cfg.Targets) == 0 {
		return errors.New("no targets")
	}
	for i, t := range cfg.Targets {
		if t.Domain == "" {
			return fmt.Errorf("target #%d: empty domain", i)
		}
	}
	if cfg.Storage.Driver != "sqlite" {
		return fmt.Errorf("unknown storage driver: %q", cfg.Storage.Driver)
	}
	if cfg.Notify.Telegram.Enabled {
		if cfg.Notify.Telegram.Token == "" {
			return errors.New("telegram token is empty")
		}
		if cfg.Notify.Telegram.ChatID == "" {
			return errors.New("telegram chat_id is empty")
		}
	}

	for _, c := range cfg.Notify.OnChanges {
		switch c {
		case "new", "gone", "modified": // ok
		default:
			return fmt.Errorf("unknown change type %q", c)
		}
	}

	if cfg.Stages.Ports.TopPorts <= 0 {
		return errors.New("ports.top_ports must be > 0")
	}
	if cfg.Stages.Ports.Rate <= 0 {
		return errors.New("ports.rate must be > 0")
	}

	if cfg.Stages.HTTP.Threads <= 0 {
		return errors.New("http.threads must be > 0")
	}

	if cfg.Stages.Subdomains.Timeout < time.Minute {
		return errors.New("subdomains.timeout must be >= 1m")
	}
	if cfg.Stages.Subdomains.Threads <= 0 {
		return errors.New("subdomains.threads must be > 0")
	}

	if len(cfg.Stages.Resolve.Resolvers) < 0 {
		return errors.New("resolve.resolves must be > 0")
	}
	if cfg.Stages.Resolve.Threads < 0 {
		return errors.New("resolve.threads must be > 0")
	}

	return nil
}

func Load(path string) (*Config, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config %s: %w", path, err)
	}

	expanded := os.ExpandEnv(string(raw))

	cfg := defaultConfig()
	dec := yaml.NewDecoder(strings.NewReader(expanded))
	dec.KnownFields(true)

	if err := dec.Decode(&cfg); err != nil {
		return nil, fmt.Errorf("parse config %s: %w", path, err)
	}

	if err := validate(&cfg); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	return &cfg, nil
}
