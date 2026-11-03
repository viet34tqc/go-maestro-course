// Package a09 contains an intentionally unfinished student exercise.
package a09

type TenantID string
type LegacyTenantID = TenantID

func (id TenantID) String() string { return string(id) }

func ParseTenantID(raw string) (TenantID, error) {
	panic("exercise not implemented")
}
