// Package a02 contains an intentionally unfinished student exercise.
package a02

type Device struct {
	Name string
	Tags []string
}

func (d *Device) Rename(name string) { d.Name = name }

func Clone(d Device) Device {
	panic("exercise not implemented")
}
