package config

import (
	"context"
	"fmt"
	"log/slog"
	"reflect"
	"sync"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"
)

type Config struct {
	App      AppConfig      `mapstructure:"app"`
	Database DatabaseConfig `mapstructure:"database"`
}

type AppConfig struct {
	Name     string `mapstructure:"name"`
	LogLevel string `mapstructure:"log_level"`
}

type DatabaseConfig struct {
	Driver   string `mapstructure:"driver"`
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Name     string `mapstructure:"name"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	SSLMode  string `mapstructure:"sslmode"`
}

type ApplyFunc func(context.Context, Config) error

type Watcher struct {
	mu      sync.RWMutex
	current Config
	viper   *viper.Viper
	apply   ApplyFunc
	logger  *slog.Logger
}

func NewWatcher(path string, apply ApplyFunc, logger *slog.Logger) (*Watcher, error) {
	if apply == nil {
		return nil, fmt.Errorf("apply callback is required")
	}
	if logger == nil {
		logger = slog.Default()
	}

	v := viper.New()
	v.SetConfigFile(path)
	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("read config %q: %w", path, err)
	}
	initial, err := decode(v)
	if err != nil {
		return nil, err
	}
	if err := initial.Validate(); err != nil {
		return nil, err
	}

	w := &Watcher{current: initial, viper: v, apply: apply, logger: logger}
	v.OnConfigChange(func(event fsnotify.Event) {
		w.reload(event)
	})
	v.WatchConfig()
	return w, nil
}

func (w *Watcher) Current() Config {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.current
}

func (w *Watcher) reload(event fsnotify.Event) {
	w.mu.Lock()
	defer w.mu.Unlock()

	next, err := decode(w.viper)
	if err != nil {
		w.logger.Error("config reload rejected", "event", event.Op.String(), "error", err)
		return
	}
	if err := next.Validate(); err != nil {
		w.logger.Error("config reload rejected", "error", err)
		return
	}
	if reflect.DeepEqual(next, w.current) {
		return
	}

	if err := w.apply(context.Background(), next); err != nil {
		w.logger.Error("config change apply failed; retaining previous config", "error", err)
		return
	}
	w.current = next
	w.logger.Info("config reloaded and applied", "file", w.viper.ConfigFileUsed())
}

func decode(v *viper.Viper) (Config, error) {
	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return Config{}, fmt.Errorf("decode config: %w", err)
	}
	return cfg, nil
}

func (c Config) Validate() error {
	db := c.Database
	if db.Driver == "" || db.Host == "" || db.Port < 1 || db.Port > 65535 || db.Name == "" || db.User == "" {
		return fmt.Errorf("database config requires driver, host, valid port, name, and user")
	}
	return nil
}
