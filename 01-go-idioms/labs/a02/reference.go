package a02

type Device struct {
	Name string
	Tags []string
}

func (d *Device) Rename(name string) { d.Name = name }

func Clone(d Device) Device {
	d.Tags = append([]string(nil), d.Tags...)
	return d
}
