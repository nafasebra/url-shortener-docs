package config

import "github.com/redis/go-redis/v9"

// NewRedisClient returns a Redis client configured from the environment.
func (c *Config) NewRedisClient() *redis.Client {
	return redis.NewClient(&redis.Options{
		Addr:     c.RedisAddr,
		Password: c.RedisPassword,
	})
}
