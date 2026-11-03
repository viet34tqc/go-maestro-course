package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
)

type Summary struct {
	Requests, Errors int
	MaxMillis        int64
}

func IncidentSummary(input io.Reader) (Summary, error) {
	var summary Summary
	scanner := bufio.NewScanner(input)
	scanner.Buffer(make([]byte, 1024), 64*1024)
	for scanner.Scan() {
		var record struct {
			Level  string `json:"level"`
			Millis int64  `json:"duration_ms"`
		}
		if err := json.Unmarshal(scanner.Bytes(), &record); err != nil {
			return Summary{}, fmt.Errorf("log decode: %w", err)
		}
		if record.Millis < 0 {
			return Summary{}, errors.New("negative duration")
		}
		summary.Requests++
		if record.Level == "ERROR" {
			summary.Errors++
		}
		if record.Millis > summary.MaxMillis {
			summary.MaxMillis = record.Millis
		}
	}
	if err := scanner.Err(); err != nil {
		return Summary{}, err
	}
	return summary, nil
}

func main() {
	var output bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&output, nil))
	logger.Info("request", "duration_ms", int64(12))
	logger.Error("request", "duration_ms", int64(45))
	summary, err := IncidentSummary(&output)
	fmt.Println(summary, err)
}
