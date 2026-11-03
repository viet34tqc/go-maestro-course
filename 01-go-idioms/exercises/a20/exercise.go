// Package a20 contains the student exercise.
package a20

type Settings struct {
	Enabled bool
	Tags    []string
}
type Patch struct {
	Enabled *bool
	Tags    *[]string
}
type ValidationError struct{ Message string }

func (e *ValidationError) Error() string {
	panic("exercise not implemented")
}
func ValidateName(name string) error {
	panic("exercise not implemented")
}
func Apply(base Settings, patch Patch) Settings {
	panic("exercise not implemented")
}
