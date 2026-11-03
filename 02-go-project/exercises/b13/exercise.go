// Starter: implement the target function; supporting code is provided.
package main

import (
	"fmt"
	"io"
	"os"
)

func Run(args []string, out io.Writer) error { panic("exercise not implemented") }
func main() {
	if err := Run([]string{"check", "reporting"}, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
}
