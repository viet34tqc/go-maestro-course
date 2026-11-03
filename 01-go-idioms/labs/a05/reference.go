package a05

import (
	"errors"
	"time"
)

type Options struct {
	Timeout time.Duration
	Limit   int
}

func Normalize(o Options) (Options, error) {
	if o.Timeout < 0 || o.Limit < 0 {
		return Options{}, errors.New("negative option")
	}
	if o.Timeout == 0 {
		o.Timeout = time.Second
	}
	if o.Limit == 0 {
		o.Limit = 20
	}
	return o, nil
}
