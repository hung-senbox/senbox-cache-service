package cached

import (
	"context"
	"encoding/json"

	"github.com/hung-senbox/senbox-cache-service/pkg/cache"
	keys "github.com/hung-senbox/senbox-cache-service/pkg/cache/keys_cache"
)

type CachedS3Service interface {
	GetS3UrlByKey(ctx context.Context, key string) (string, error)
	// GetS3UrlByKeys returns cached URLs by object key and omits cache misses.
	GetS3UrlByKeys(ctx context.Context, objectKeys []string) (map[string]string, error)
}

type cachedS3Service struct {
	cache *cache.RedisCache
}

func NewCachedS3Service(cache *cache.RedisCache) CachedS3Service {
	return &cachedS3Service{cache: cache}
}

// ========================
// === GET CACHE ===
// ========================

func (c *cachedS3Service) GetS3UrlByKey(ctx context.Context, key string) (string, error) {
	if key == "" {
		return "", nil
	}
	return getCacheString(c.cache, ctx, keys.GetS3UrlByKeyCacheKey(key))
}

func (c *cachedS3Service) GetS3UrlByKeys(ctx context.Context, objectKeys []string) (map[string]string, error) {
	cacheKeys := make([]string, 0, len(objectKeys))
	objectKeyByCacheKey := make(map[string]string, len(objectKeys))
	for _, objectKey := range objectKeys {
		if objectKey == "" {
			continue
		}
		cacheKey := keys.GetS3UrlByKeyCacheKey(objectKey)
		if _, exists := objectKeyByCacheKey[cacheKey]; exists {
			continue
		}
		objectKeyByCacheKey[cacheKey] = objectKey
		cacheKeys = append(cacheKeys, cacheKey)
	}

	values, err := c.cache.GetStrings(ctx, cacheKeys)
	if err != nil {
		return nil, err
	}

	urls := make(map[string]string, len(values))
	for cacheKey, value := range values {
		// Match GetS3UrlByKey for both raw and JSON-encoded strings.
		var url string
		if err := json.Unmarshal([]byte(value), &url); err != nil {
			url = value
		}
		if url != "" {
			urls[objectKeyByCacheKey[cacheKey]] = url
		}
	}
	return urls, nil
}
