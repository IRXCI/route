package app

import "time"

type CacheConfig struct {
	Size int
	TTL  time.Duration
}

func DefaultCacheConfig() CacheConfig {
	return CacheConfig{
		Size: 1000,
		TTL:  1 * time.Minute,
	}
}
