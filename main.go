package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Interval int            `yaml:"interval"`
	Telegram TelegramConfig `yaml:"telegram"`
	Hosts    []Host         `yaml:"hosts"`
}

type TelegramConfig struct {
	Token  string `yaml:"token"`
	ChatID string `yaml:"chat_id"`
}

type Host struct {
	Name   string `yaml:"name"`
	Type   string `yaml:"type"`   // tcp or http
	Target string `yaml:"target"` // host:port or URL
}

func loadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func main() {
	cfg, err := loadConfig("config.yaml")
	if err != nil {
		log.Fatalf("load config.yaml: %v", err)
	}

	if cfg.Interval <= 0 {
		log.Fatalf("interval must be > 0, got %d", cfg.Interval)
	}
	if len(cfg.Hosts) == 0 {
		log.Fatalf("hosts list is empty")
	}

	log.Printf("healthchecker started: %d hosts, interval %ds", len(cfg.Hosts), cfg.Interval)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	ticker := time.NewTicker(time.Duration(cfg.Interval) * time.Second)
	defer ticker.Stop()

	prev := make(map[string]bool)

	prev = processResults(runRound(ctx, cfg.Hosts), prev, cfg)

	for {
		select {
		case <-ctx.Done():
			log.Println("shutting down")
			return
		case <-ticker.C:
			current := runRound(ctx, cfg.Hosts)
			if ctx.Err() != nil {
				return
			}
			prev = processResults(current, prev, cfg)
		}
	}
}
