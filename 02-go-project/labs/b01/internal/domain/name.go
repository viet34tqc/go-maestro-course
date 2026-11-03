// Package domain owns name invariants, without transport imports.
package domain

import "errors"

type Name string

func NewName(raw string) (Name, error) {
	if raw == "" {
		return "", errors.New("empty name")
	}
	return Name(raw), nil
}
