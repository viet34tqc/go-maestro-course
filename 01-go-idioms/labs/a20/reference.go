// Package a20 demonstrates Zero value, nil, presence và typed nil.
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
	if e == nil {
		return "<nil validation error>"
	}
	return e.Message
}
func ValidateName(name string) error {
	if name == "" {
		return &ValidationError{Message: "empty name"}
	}
	return nil
}
func Apply(base Settings, patch Patch) Settings {
	out := base
	if base.Tags != nil {
		out.Tags = append([]string{}, base.Tags...)
	}
	if patch.Enabled != nil {
		out.Enabled = *patch.Enabled
	}
	if patch.Tags != nil {
		if *patch.Tags == nil {
			out.Tags = nil
		} else {
			out.Tags = append([]string{}, (*patch.Tags)...)
		}
	}
	return out
}
