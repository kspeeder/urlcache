package remoteurlcache

import (
	"context"
	"errors"
	"time"
)

const (
	ServerURL = ""
	AuthHeader    = ""
)

type Client struct {
}

func New(baseURL, authHeader string, timeout time.Duration) *Client {
	return &Client{}
}

func (c *Client) Put(ctx context.Context, key, urlStr string) error {
	return errors.New("not supported")
}

func (c *Client) Get(ctx context.Context, key string) ([]string, error) {
	return nil, errors.New("not supported")
}
