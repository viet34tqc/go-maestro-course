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
	// An allowlist prevents treating user language input as a filesystem path.
	if lang != "vi" && lang != "en" {
		lang = "en"
	}
	messages, err := loadLocale(lang)
	if err != nil {
		return "", err
	}
	text, ok := messages[key]
	if !ok && lang != "en" {
		messages, err = loadLocale("en")
		if err != nil {
			return "", err
		}
		text, ok = messages[key]
	}
	if !ok {
		return "", fmt.Errorf("%w: %s", ErrMissing, key)
	}
	return strings.ReplaceAll(text, "{name}", name), nil
}

func main() {
	greeting, err := Translate("vi", "hello", "Lan")
	fmt.Println(greeting, err)
	fallback, err := Translate("vi", "ready", "")
	fmt.Println(fallback, err)
}
