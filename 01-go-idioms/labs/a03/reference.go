package a03

type Namer interface{ Name() string }
type Device struct{ Value string }

func (d *Device) Name() string {
	if d == nil {
		return "(nil)"
	}
	return d.Value
}

type Named interface {
	Namer
	Valid() bool
}

var _ Namer = (*Device)(nil)

func ReadName(v any) (string, bool) {
	n, ok := v.(Namer)
	if !ok {
		return "", false
	}
	return n.Name(), true
}
