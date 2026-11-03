package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

func Run(args []string, out io.Writer) error {
	if out == nil {
		return errors.New("missing output")
	}
	if len(args) != 2 || args[0] != "check" {
		return errors.New("usage: tool check NAME")
	}
	name := strings.TrimSpace(args[1])
	if name == "" {
		return errors.New("NAME cannot be empty")
	}
	_, err := fmt.Fprintf(out, "checked %s\n", name)
	return err
}
func main() {
	if err := Run([]string{"check", "reporting"}, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
}
