package a06

import (
	"errors"
	"time"
)

type Client struct {
	timeout time.Duration
	name    string
}
type Option func(*Client) error

func (c *Client) Timeout() time.Duration { return c.timeout }
func (c *Client) Name() string           { return c.name }

func WithTimeout(d time.Duration) Option {
	return func(c *Client) error {
		if d <= 0 {
			return errors.New("timeout must be positive")
		}
		c.timeout = d
		return nil
	}
}
func WithName(name string) Option {
	return func(c *Client) error {
		if name == "" {
			return errors.New("name required")
		}
		c.name = name
		return nil
	}
}
func NewClient(opts ...Option) (*Client, error) {
	c := &Client{timeout: time.Second, name: "default"}
	for _, opt := range opts {
		if opt == nil {
			return nil, errors.New("nil option")
		}
		if err := opt(c); err != nil {
			return nil, err
		}
	}
	return c, nil
}
