package a15

import (
	"bytes"
	"encoding/json"
	"errors"
	"strconv"
)

type Port int

func (p Port) MarshalJSON() ([]byte, error) {
	if p < 1 || p > 65535 {
		return nil, errors.New("invalid port")
	}
	return []byte(strconv.Itoa(int(p))), nil
}
func (p *Port) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if bytes.Equal(data, []byte("null")) {
		return errors.New("null port")
	}
	var raw string
	if len(data) > 0 && data[0] == '"' {
		if err := json.Unmarshal(data, &raw); err != nil {
			return err
		}
	} else {
		var number json.Number
		if err := json.Unmarshal(data, &number); err != nil {
			return err
		}
		raw = number.String()
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 || n > 65535 {
		return errors.New("invalid port")
	}
	*p = Port(n)
	return nil
}
