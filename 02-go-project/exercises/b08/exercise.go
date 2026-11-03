// Starter: implement the target function; supporting code is provided.
package main

import (
	"fmt"
)

type Result struct {
	Name string
	Err  error
}

func Check(results []Result) error { panic("exercise not implemented") }
func main()                        { fmt.Println(Check([]Result{{Name: "vet"}, {Name: "tests"}})) }
