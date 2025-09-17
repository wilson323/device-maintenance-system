package config

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/ory/dockertest/v3"
	"github.com/ory/dockertest/v3/docker"
)

// TestRedis represents a test Redis connection
type TestRedis struct {
	Client    *redis.Client
	Pool      *dockertest.Pool
	Resource  *dockertest.Resource
	Config    *TestConfig
	Cleanup   func()
}

// SetupTestRedis sets up a test Redis instance using Docker
func SetupTestRedis(config *TestConfig) (*TestRedis, error) {
	// Skip Docker setup if using existing Redis
	if os.Getenv("TEST_USE_EXISTING_REDIS") == "true" {
		return connectToExistingRedis(config)
	}

	// Use Docker for isolated testing
	pool, err := dockertest.NewPool("")
	if err != nil {
		return nil, fmt.Errorf("could not connect to Docker: %w", err)
	}

	// Pull Redis image
	err = pool.Client.PullImage(docker.PullImageOptions{
		Repository: "redis",
		Tag:        "7-alpine",
	}, docker.AuthConfiguration{})
	if err != nil {
		return nil, fmt.Errorf("could not pull Redis image: %w", err)
	}

	// Run Redis container
	resource, err := pool.RunWithOptions(&dockertest.RunOptions{
		Repository: "redis",
		Tag:        "7-alpine",
		PortBindings: map[docker.Port][]docker.PortBinding{
			"6379/tcp": {{HostIP: "", HostPort: "0"}},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("could not start Redis container: %w", err)
	}

	// Configure cleanup function
	cleanup := func() {
		if err := pool.Purge(resource); err != nil {
			log.Printf("Could not purge Redis resource: %s", err)
		}
	}

	// Exponential backoff-retry for Redis connection
	var client *redis.Client

	if err := pool.Retry(func() error {
		addr := fmt.Sprintf("localhost:%s", resource.GetPort("6379/tcp"))
		client = redis.NewClient(&redis.Options{
			Addr:         addr,
			Password:     config.RedisPassword,
			DB:           config.RedisDB,
			DialTimeout:  5 * time.Second,
			ReadTimeout:  5 * time.Second,
			WriteTimeout: 5 * time.Second,
			PoolSize:     10,
		})

		return client.Ping(context.Background()).Err()
	}); err != nil {
		cleanup()
		return nil, fmt.Errorf("could not connect to Redis: %w", err)
	}

	return &TestRedis{
		Client:   client,
		Pool:     pool,
		Resource: resource,
		Config:   config,
		Cleanup:  cleanup,
	}, nil
}

// connectToExistingRedis connects to an existing Redis instance for testing
func connectToExistingRedis(config *TestConfig) (*TestRedis, error) {
	client := redis.NewClient(&redis.Options{
		Addr:         config.GetRedisAddr(),
		Password:     config.RedisPassword,
		DB:           config.RedisDB,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
		PoolSize:     10,
	})

	if err := client.Ping(context.Background()).Err(); err != nil {
		return nil, fmt.Errorf("could not connect to existing Redis: %w", err)
	}

	cleanup := func() {
		// Clean up test data but don't close the connection
		CleanupRedisData(client)
	}

	return &TestRedis{
		Client:  client,
		Config:  config,
		Cleanup: cleanup,
	}, nil
}

// CleanupRedisData removes test data from Redis
func CleanupRedisData(client *redis.Client) {
	ctx := context.Background()

	// Get all keys
	keys, err := client.Keys(ctx, "*").Result()
	if err != nil {
		log.Printf("Could not get Redis keys: %s", err)
		return
	}

	// Delete all keys
	if len(keys) > 0 {
		if err := client.Del(ctx, keys...).Err(); err != nil {
			log.Printf("Could not delete Redis keys: %s", err)
		}
	}
}

// Close closes the Redis connection and cleans up resources
func (tr *TestRedis) Close() error {
	if tr.Cleanup != nil {
		tr.Cleanup()
	}

	if tr.Client != nil {
		return tr.Client.Close()
	}

	return nil
}

// Set sets a key-value pair in Redis
func (tr *TestRedis) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	return tr.Client.Set(ctx, key, value, expiration).Err()
}

// Get gets a value from Redis
func (tr *TestRedis) Get(ctx context.Context, key string) (string, error) {
	return tr.Client.Get(ctx, key).Result()
}

// Delete deletes a key from Redis
func (tr *TestRedis) Delete(ctx context.Context, key string) error {
	return tr.Client.Del(ctx, key).Err()
}

// Exists checks if a key exists in Redis
func (tr *TestRedis) Exists(ctx context.Context, key string) (bool, error) {
	count, err := tr.Client.Exists(ctx, key).Result()
	return count > 0, err
}

// FlushAll removes all keys from Redis
func (tr *TestRedis) FlushAll(ctx context.Context) error {
	return tr.Client.FlushAll(ctx).Err()
}

// HSet sets a hash field in Redis
func (tr *TestRedis) HSet(ctx context.Context, key string, values ...interface{}) error {
	return tr.Client.HSet(ctx, key, values...).Err()
}

// HGet gets a hash field from Redis
func (tr *TestRedis) HGet(ctx context.Context, key, field string) (string, error) {
	return tr.Client.HGet(ctx, key, field).Result()
}

// HGetAll gets all hash fields from Redis
func (tr *TestRedis) HGetAll(ctx context.Context, key string) (map[string]string, error) {
	return tr.Client.HGetAll(ctx, key).Result()
}

// HDel deletes hash fields from Redis
func (tr *TestRedis) HDel(ctx context.Context, key string, fields ...string) error {
	return tr.Client.HDel(ctx, key, fields...).Err()
}

// Publish publishes a message to a channel
func (tr *TestRedis) Publish(ctx context.Context, channel string, message interface{}) error {
	return tr.Client.Publish(ctx, channel, message).Err()
}

// Subscribe subscribes to channels
func (tr *TestRedis) Subscribe(ctx context.Context, channels ...string) *redis.PubSub {
	return tr.Client.Subscribe(ctx, channels...)
}

// LPush pushes a value to the left of a list
func (tr *TestRedis) LPush(ctx context.Context, key string, values ...interface{}) error {
	return tr.Client.LPush(ctx, key, values...).Err()
}

// RPush pushes a value to the right of a list
func (tr *TestRedis) RPush(ctx context.Context, key string, values ...interface{}) error {
	return tr.Client.RPush(ctx, key, values...).Err()
}

// LPop pops a value from the left of a list
func (tr *TestRedis) LPop(ctx context.Context, key string) (string, error) {
	return tr.Client.LPop(ctx, key).Result()
}

// RPop pops a value from the right of a list
func (tr *TestRedis) RPop(ctx context.Context, key string) (string, error) {
	return tr.Client.RPop(ctx, key).Result()
}

// LRange gets a range of values from a list
func (tr *TestRedis) LRange(ctx context.Context, key string, start, stop int64) ([]string, error) {
	return tr.Client.LRange(ctx, key, start, stop).Result()
}

// Incr increments a key's value
func (tr *TestRedis) Incr(ctx context.Context, key string) (int64, error) {
	return tr.Client.Incr(ctx, key).Result()
}

// Decr decrements a key's value
func (tr *TestRedis) Decr(ctx context.Context, key string) (int64, error) {
	return tr.Client.Decr(ctx, key).Result()
}

// Expire sets a key's expiration time
func (tr *TestRedis) Expire(ctx context.Context, key string, expiration time.Duration) error {
	return tr.Client.Expire(ctx, key, expiration).Err()
}

// TTL gets a key's time to live
func (tr *TestRedis) TTL(ctx context.Context, key string) (time.Duration, error) {
	return tr.Client.TTL(ctx, key).Result()
}