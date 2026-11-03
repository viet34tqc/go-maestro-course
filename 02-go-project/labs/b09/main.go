package main

import (
	"crypto/sha256"
	"fmt"
	"sort"
	"strings"
)

func Digest(files map[string]string) string {
	keys := make([]string, 0, len(files))
	for k := range files {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for _, k := range keys {
		fmt.Fprintf(&b, "%d:%s%d:%s", len(k), k, len(files[k]), files[k])
	}
	return fmt.Sprintf("%x", sha256.Sum256([]byte(b.String())))
}
func main() { fmt.Println(Digest(map[string]string{"go.mod": "go 1.25.0", "main.go": "package main"})) }
