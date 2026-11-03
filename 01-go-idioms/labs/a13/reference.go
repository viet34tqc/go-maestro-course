package a13

import (
	"errors"
	"fmt"
)

var ErrMissing = errors.New("missing")

type SourceError struct{ Source string }

func (e *SourceError) Error() string { return "source: " + e.Source }

func Load(id string, fetch func(string) (string, error)) (string, error) {
	if fetch == nil {
		return "", errors.New("fetch required")
	}
	v, err := fetch(id)
	if err != nil {
		return "", fmt.Errorf("load %q: %w", id, err)
	}
	return v, nil
}
