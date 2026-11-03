package main

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

//go:embed assets/*.json
var localeFiles embed.FS
var ErrMissing = errors.New("translation missing")

func loadLocale(lang string) (map[string]string, error) {
	data, err := localeFiles.ReadFile("assets/" + lang + ".json")
	if err != nil {
		return nil, err
	}
	var messages map[string]string
	err = json.Unmarshal(data, &messages)
	return messages, err
}

func Translate(lang, key, name string) (string, error) {
	panic("exercise not implemented")
}

func main() {
	greeting, err := Translate("vi", "hello", "Lan")
	fmt.Println(greeting, err)
	fallback, err := Translate("vi", "ready", "")
	fmt.Println(fallback, err)
}

// References keep the intentional starter compiling before implementation.
var (
	_ = embed.FS{}
	_ = json.Valid
	_ = errors.New
	_ = fmt.Sprint
	_ = strings.TrimSpace
)
