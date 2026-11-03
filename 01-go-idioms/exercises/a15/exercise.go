// Package a15 contains an intentionally unfinished student exercise.
package a15

type Port int

func (p Port) MarshalJSON() ([]byte, error)     { panic("exercise not implemented") }
func (p *Port) UnmarshalJSON(data []byte) error { panic("exercise not implemented") }
