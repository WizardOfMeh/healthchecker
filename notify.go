package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

const telegramAPIURL = "https://api.telegram.org/bot%s/sendMessage"

type telegramRequest struct {
	ChatID string `json:"chat_id"`
	Text   string `json:"text"`
}

var tgClient = &http.Client{Timeout: 10 * time.Second}

// processResults compares the current state against the previous round and
// returns the new one, alerting only where a host flipped.
func processResults(current, prev map[string]bool, cfg *Config) map[string]bool {
	next := make(map[string]bool, len(current))

	for name, up := range current {
		next[name] = up
		wasUp, known := prev[name]

		if !known {
			log.Printf("status %q: %s", name, statusText(up))
			continue
		}

		if wasUp == up {
			continue
		}

		msg := formatAlert(name, wasUp, up)
		log.Printf("state change: %s", msg)

		// Fire and forget: a slow Telegram API must not stall the round.
		go sendTelegram(cfg.Telegram.Token, cfg.Telegram.ChatID, msg)
	}

	return next
}

func sendTelegram(token, chatID, text string) {
	url := fmt.Sprintf(telegramAPIURL, token)
	body, err := json.Marshal(telegramRequest{ChatID: chatID, Text: text})
	if err != nil {
		log.Printf("marshal telegram request: %v", err)
		return
	}

	resp, err := tgClient.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		log.Printf("send telegram message: %v", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Printf("telegram API returned status %d", resp.StatusCode)
	}
}

func statusText(up bool) string {
	if up {
		return "UP"
	}
	return "DOWN"
}

func formatAlert(name string, wasUp, nowUp bool) string {
	if wasUp && !nowUp {
		return name + " is down"
	}
	return name + " is up"
}
