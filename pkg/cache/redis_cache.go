package cache

import (
	"context"
	"encoding/json"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

type RedisCache struct {
	client *goredis.Client
}

func NewRedisCache(client *goredis.Client) *RedisCache {
	return &RedisCache{client: client}
}

func (r *RedisCache) Set(ctx context.Context, key string, value interface{}, ttlSeconds int) error {
	switch v := value.(type) {
	case string:
		return r.client.Set(ctx, key, v, time.Duration(ttlSeconds)*time.Second).Err()
	default:
		data, err := json.Marshal(v)
		if err != nil {
			return err
		}
		return r.client.Set(ctx, key, data, time.Duration(ttlSeconds)*time.Second).Err()
	}
}

func (r *RedisCache) Get(ctx context.Context, key string, dest interface{}) error {
	val, err := r.client.Get(ctx, key).Result()
	if err == goredis.Nil {
		return nil
	}
	if err != nil {
		return err
	}

	// Nếu dest là *string, thử unmarshal JSON trước
	// Nếu thất bại (có thể là plain string), gán trực tiếp
	if strPtr, ok := dest.(*string); ok {
		var unmarshaled string
		if err := json.Unmarshal([]byte(val), &unmarshaled); err == nil {
			*strPtr = unmarshaled
			return nil
		}
		// Nếu unmarshal thất bại, có thể là plain string (không có JSON encoding)
		*strPtr = val
		return nil
	}

	return json.Unmarshal([]byte(val), dest)
}

// GetStrings reads raw string values in one Redis pipeline and omits missing keys.
func (r *RedisCache) GetStrings(ctx context.Context, keys []string) (map[string]string, error) {
	values := make(map[string]string, len(keys))
	if len(keys) == 0 {
		return values, nil
	}

	pipe := r.client.Pipeline()
	commands := make([]*goredis.StringCmd, 0, len(keys))
	for _, key := range keys {
		commands = append(commands, pipe.Get(ctx, key))
	}
	if _, err := pipe.Exec(ctx); err != nil && err != goredis.Nil {
		return nil, err
	}
	for i, command := range commands {
		value, err := command.Result()
		if err == goredis.Nil {
			continue
		}
		if err != nil {
			return nil, err
		}
		values[keys[i]] = value
	}
	return values, nil
}

func (r *RedisCache) Eval(ctx context.Context, script string, keys []string, args ...interface{}) error {
	return r.client.Eval(ctx, script, keys, args...).Err()
}

func (r *RedisCache) Delete(ctx context.Context, key string) error {
	return r.client.Del(ctx, key).Err()
}

// Scan returns a page of keys matching pattern and the cursor for the next page.
func (r *RedisCache) Scan(ctx context.Context, cursor uint64, pattern string, count int64) ([]string, uint64, error) {
	return r.client.Scan(ctx, cursor, pattern, count).Result()
}
