// Package a06 contains an intentionally unfinished student exercise.
package a06

import (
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
	panic("exercise not implemented")
}
func WithName(name string) Option {
	panic("exercise not implemented")
}
func NewClient(opts ...Option) (*Client, error) {
	panic("exercise not implemented")
}
