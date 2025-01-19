package cache

import (
	"context"
	"errors"
	"github.com/aliyun/alibabacloud-kms-agent/internal/conf"
)

const (
	CacheTypeInMemory = "InMemory"
)

var (
	ErrorCacheStoreInvalidCacheType = errors.New("invalid cache type")
)

type Cache interface {
	Put(ctx context.Context, key string, value interface{}) error
	Get(ctx context.Context, key string) (interface{}, error)
	Delete(ctx context.Context, key string) error
	GetCacheType() string
}

func NewCacheStore(cfg conf.CacheConfig) (Cache, error) {
	switch *cfg.CacheType {
	case CacheTypeInMemory:
		cs := NewInMemoryCache(*cfg.CacheSize, *cfg.TtlSeconds, *cfg.EnableLRU)
		return cs, nil
	default:
		return nil, ErrorCacheStoreInvalidCacheType
	}
}
