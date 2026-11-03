package a01

type Device struct {
	Name string
	Tags []string
}

func Snapshot(name string, tags []string) Device {
	return Device{Name: name, Tags: append([]string(nil), tags...)}
}
