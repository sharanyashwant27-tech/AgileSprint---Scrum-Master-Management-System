package redisx

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

type Client struct {
	rdb *redis.Client
}

func Connect(redisURL string) (*Client, error) {
	opts, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, err
	}
	rdb := redis.NewClient(opts)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, err
	}
	return &Client{rdb: rdb}, nil
}

func (c *Client) Available() bool {
	return c != nil && c.rdb != nil
}

func (c *Client) Publish(ctx context.Context, channel string, payload any) {
	if !c.Available() {
		return
	}
	b, err := json.Marshal(payload)
	if err != nil {
		return
	}
	if err := c.rdb.Publish(ctx, channel, b).Err(); err != nil {
		log.Printf("redis publish: %v", err)
	}
}

func (c *Client) Subscribe(ctx context.Context, channel string) *redis.PubSub {
	if !c.Available() {
		return nil
	}
	return c.rdb.Subscribe(ctx, channel)
}

func (c *Client) SetJSON(ctx context.Context, key string, v any, ttl time.Duration) error {
	if !c.Available() {
		return nil
	}
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return c.rdb.Set(ctx, key, b, ttl).Err()
}

func (c *Client) GetJSON(ctx context.Context, key string, dest any) (bool, error) {
	if !c.Available() {
		return false, nil
	}
	b, err := c.rdb.Get(ctx, key).Bytes()
	if err == redis.Nil {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, json.Unmarshal(b, dest)
}

func (c *Client) Invalidate(ctx context.Context, keys ...string) {
	if !c.Available() || len(keys) == 0 {
		return
	}
	_ = c.rdb.Del(ctx, keys...).Err()
}

func (c *Client) Close() error {
	if !c.Available() {
		return nil
	}
	return c.rdb.Close()
}
