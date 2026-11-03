package a09

import (
	"errors"
	"strings"
)

type TenantID string
type LegacyTenantID = TenantID

func (id TenantID) String() string { return string(id) }

func ParseTenantID(raw string) (TenantID, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", errors.New("tenant required")
	}
	return TenantID(raw), nil
}
