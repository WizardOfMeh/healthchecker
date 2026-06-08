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
	// todo переделать на флаги комендной строки или енв
	cfg, err := loadConfig("config.yaml")
	if err != nil {
		log.Fatalf("Не удалось загрузить config.yaml: %v", err)
	}

	if cfg.Interval <= 0 {
		log.Fatalf("Interval должен быть > 0, получено: %d", cfg.Interval)
	}
	if len(cfg.Hosts) == 0 {
		log.Fatalf("Список hosts пуст")
	}

	log.Printf("Healthcheck запущен: %d хостов, интервал %d сек.", len(cfg.Hosts), cfg.Interval)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	ticker := time.NewTicker(time.Duration(cfg.Interval) * time.Second)
	defer ticker.Stop()

	prev := make(map[string]bool)

	prev = processResults(runRound(ctx, cfg.Hosts), prev, cfg)

	for {
		select {
		case <-ctx.Done():
			log.Println("Сворачиваемся")
			return
		case <-ticker.C:
			current := runRound(ctx, cfg.Hosts)
			prev = processResults(current, prev, cfg)
		}
	}
}
