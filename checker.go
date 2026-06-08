package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

type Result struct {
	Name string
	Up   bool
}

const checkTimeout = 5 * time.Second

var httpClient = &http.Client{
	Timeout: checkTimeout,
}

func runRound(ctx context.Context, hosts []Host) map[string]bool {
	results := make(map[string]bool, len(hosts))
	var mu sync.Mutex
	var wg sync.WaitGroup

	for _, h := range hosts {
		wg.Add(1)
		go func(host Host) {
			defer wg.Done()
			// fmt.Println ("DEBUG: start checking, host.Name) // убрать
			r := check(ctx, host)
			mu.Lock()
			results[r.Name] = r.Up
			mu.Unlock()
		}(h)
	}

	wg.Wait()
	return results
}

func check(ctx context.Context, h Host) Result {
	switch strings.ToLower(h.Type) {
	case "tcp":
		return checkTCP(ctx, h)
	case "http":
		return checkHTTP(ctx, h)
	default:
		log.Printf("Неизвестный тип проверки %q для хоста %q", h.Type, h.Name)
		return Result{Name: h.Name, Up: false}
	}
}

func checkTCP(ctx context.Context, h Host) Result {
	dialer := net.Dialer{Timeout: checkTimeout}
	conn, err := dialer.DialContext(ctx, "tcp", h.Target)
	if err != nil {
		// не достучались
		log.Printf("TCP недоступен %q (%s): %v", h.Name, h.Target, err)
		return Result{Name: h.Name, Up: false}
	}
	_ = conn.Close()
	return Result{Name: h.Name, Up: true}
}

func checkHTTP(ctx context.Context, h Host) Result {
	req, err := http.NewRequestWithContext(ctx, "GET", h.Target, nil)
	if err != nil {
		return Result{Name: h.Name, Up: false}
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		log.Printf("HTTP-проверка %q (%s): %v", h.Name, h.Target, err)
		return Result{Name: h.Name, Up: false}
	}
	defer resp.Body.Close()

	up := resp.StatusCode < 500
	if !up {
		log.Printf("HTTP-проверка %q (%s): код %d", h.Name, h.Target, resp.StatusCode)
	}
	return Result{Name: h.Name, Up: up}
}
