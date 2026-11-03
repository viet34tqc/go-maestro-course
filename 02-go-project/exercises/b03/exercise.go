// Starter: implement the target function; supporting code is provided.
package main

import (
	"fmt"
	"time"
)

type Config struct {
	Port    int
	Timeout time.Duration
}

func Load(env map[string]string) (Config, error) { panic("exercise not implemented") }
func main()                                      { cfg, err := Load(map[string]string{"PORT": "9005"}); fmt.Println(cfg, err) }
