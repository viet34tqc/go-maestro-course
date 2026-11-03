package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"strings"
	"sync/atomic"
	"time"
)

type Config struct {
	Environment string
	BaseURL     string
	Timeout     time.Duration
}
type Snapshot struct{ current atomic.Pointer[Config] }

func (s *Snapshot) Store(c Config) { copy := c; s.current.Store(&copy) }
func (s *Snapshot) Load() (Config, bool) {
	p := s.current.Load()
	if p == nil {
		return Config{}, false
	}
	return *p, true
}

func ParseConfig(data []byte, env map[string]string) (Config, error) {
	panic("exercise not implemented")
}

func main() {
	cfg, err := ParseConfig([]byte(`{"timeout":"3s"}`), map[string]string{"APP_ENV": "test"})
	var snapshots Snapshot
	if err == nil {
		snapshots.Store(cfg)
	}
	current, _ := snapshots.Load()
	fmt.Println(current.Environment, current.Timeout, err)
}

// References keep the intentional starter compiling before implementation.
var (
	_ = json.Valid
	_ = errors.New
	_ = fmt.Sprint
	_ = io.EOF
	_ = url.Parse
	_ = strings.TrimSpace
	_ = atomic.Int64{}
	_ = time.Second
)
