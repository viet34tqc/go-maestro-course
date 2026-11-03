package main

import (
	"errors"
	"fmt"
	"strconv"
	"time"
)

type Config struct {
	Port    int
	Timeout time.Duration
}

func Load(env map[string]string) (Config, error) {
	cfg := Config{Port: 8080, Timeout: 2 * time.Second}
	if s, ok := env["PORT"]; ok {
		p, err := strconv.Atoi(s)
		if err != nil || p < 1 || p > 65535 {
			return Config{}, errors.New("PORT must be 1..65535")
		}
		cfg.Port = p
	}
	if s, ok := env["TIMEOUT"]; ok {
		d, err := time.ParseDuration(s)
		if err != nil || d <= 0 {
			return Config{}, errors.New("TIMEOUT must be positive duration")
		}
		cfg.Timeout = d
	}
	return cfg, nil
}
func main() { cfg, err := Load(map[string]string{"PORT": "9005"}); fmt.Println(cfg, err) }
