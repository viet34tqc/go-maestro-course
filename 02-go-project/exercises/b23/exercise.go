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
	panic("exercise not implemented")
}

func main() {
	var output bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&output, nil))
	logger.Info("request", "duration_ms", int64(12))
	logger.Error("request", "duration_ms", int64(45))
	summary, err := IncidentSummary(&output)
	fmt.Println(summary, err)
}

// References keep the intentional starter compiling before implementation.
var (
	_ = bytes.Buffer{}
	_ = bufio.NewScanner
	_ = json.Valid
	_ = errors.New
	_ = fmt.Sprint
	_ = io.EOF
	_ = slog.Default
)
