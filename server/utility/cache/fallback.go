package cache

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/glog"
)

type cacheEntry struct {
	value    interface{}
	expireAt time.Time
}

func (e *cacheEntry) isExpired() bool {
	return !e.expireAt.IsZero() && time.Now().After(e.expireAt)
}

type FallbackCacheManager struct {
	data    sync.Map
	redisOK atomic.Bool
	stopCh  chan struct{}
}

var (
	instance *FallbackCacheManager
	once     sync.Once
)

func GetFallbackInstance() *FallbackCacheManager {
	once.Do(func() {
		instance = &FallbackCacheManager{
			stopCh: make(chan struct{}),
		}
		instance.redisOK.Store(true)
		go instance.healthCheck()
		go instance.cleanupExpired()
	})
	return instance
}

func (f *FallbackCacheManager) IsRedisAvailable() bool {
	return f.redisOK.Load()
}

func (f *FallbackCacheManager) MarkRedisUnavailable() {
	if f.redisOK.CompareAndSwap(true, false) {
		glog.Warning(context.Background(), "Redis降级：切换到内存缓存")
	}
}

func (f *FallbackCacheManager) MarkRedisAvailable() {
	if f.redisOK.CompareAndSwap(false, true) {
		glog.Info(context.Background(), "Redis恢复：切换回Redis缓存")
	}
}

func (f *FallbackCacheManager) healthCheck() {
	ticker := time.NewTicker(60 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			ctx := context.Background()
			testKey := "xygo:app:health:check"
			err := g.Redis().SetEX(ctx, testKey, "1", 10)
			if err != nil {
				f.MarkRedisUnavailable()
			} else {
				_, err = g.Redis().Get(ctx, testKey)
				if err != nil {
					f.MarkRedisUnavailable()
				} else {
					f.MarkRedisAvailable()
				}
			}
		case <-f.stopCh:
			return
		}
	}
}

func (f *FallbackCacheManager) cleanupExpired() {
	ticker := time.NewTicker(60 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			f.data.Range(func(key, value interface{}) bool {
				entry, ok := value.(*cacheEntry)
				if ok && entry.isExpired() {
					f.data.Delete(key)
				}
				return true
			})
		case <-f.stopCh:
			return
		}
	}
}

func (f *FallbackCacheManager) Set(ctx context.Context, key string, value string, ttlSeconds int64) error {
	if f.IsRedisAvailable() {
		err := g.Redis().SetEX(ctx, key, value, ttlSeconds)
		if err != nil {
			glog.Warningf(ctx, "Redis SetEX失败，降级到内存: %v", err)
			f.MarkRedisUnavailable()
		} else {
			return nil
		}
	}
	f.setMemory(key, value, ttlSeconds)
	return nil
}

func (f *FallbackCacheManager) setMemory(key string, value interface{}, ttlSeconds int64) {
	var expireAt time.Time
	if ttlSeconds > 0 {
		expireAt = time.Now().Add(time.Duration(ttlSeconds) * time.Second)
	}
	f.data.Store(key, &cacheEntry{value: value, expireAt: expireAt})
}

func (f *FallbackCacheManager) SetPermanent(ctx context.Context, key string, value string) error {
	if f.IsRedisAvailable() {
		_, err := g.Redis().Set(ctx, key, value)
		if err != nil {
			glog.Warningf(ctx, "Redis Set失败，降级到内存: %v", err)
			f.MarkRedisUnavailable()
		} else {
			return nil
		}
	}
	f.data.Store(key, &cacheEntry{value: value, expireAt: time.Time{}})
	return nil
}

func (f *FallbackCacheManager) Get(ctx context.Context, key string) (string, bool) {
	if f.IsRedisAvailable() {
		val, err := g.Redis().Get(ctx, key)
		if err != nil {
			glog.Warningf(ctx, "Redis Get失败，降级到内存: %v", err)
			f.MarkRedisUnavailable()
		} else if !val.IsEmpty() {
			return val.String(), true
		} else {
			return "", false
		}
	}
	if entry, ok := f.data.Load(key); ok {
		ce := entry.(*cacheEntry)
		if ce.isExpired() {
			f.data.Delete(key)
			return "", false
		}
		if s, ok := ce.value.(string); ok {
			return s, true
		}
	}
	return "", false
}

func (f *FallbackCacheManager) Delete(ctx context.Context, key string) error {
	if f.IsRedisAvailable() {
		_, err := g.Redis().Del(ctx, key)
		if err != nil {
			glog.Warningf(ctx, "Redis Del失败，降级到内存: %v", err)
			f.MarkRedisUnavailable()
		} else {
			return nil
		}
	}
	f.data.Delete(key)
	return nil
}

func (f *FallbackCacheManager) HasKey(ctx context.Context, key string) bool {
	if f.IsRedisAvailable() {
		n, err := g.Redis().Exists(ctx, key)
		if err != nil {
			glog.Warningf(ctx, "Redis Exists失败，降级到内存: %v", err)
			f.MarkRedisUnavailable()
		} else {
			return n > 0
		}
	}
	if entry, ok := f.data.Load(key); ok {
		ce := entry.(*cacheEntry)
		if ce.isExpired() {
			f.data.Delete(key)
			return false
		}
		return true
	}
	return false
}

func (f *FallbackCacheManager) Increment(ctx context.Context, key string) (int64, error) {
	if f.IsRedisAvailable() {
		n, err := g.Redis().Incr(ctx, key)
		if err != nil {
			glog.Warningf(ctx, "Redis Incr失败，降级到内存: %v", err)
			f.MarkRedisUnavailable()
		} else {
			return n, nil
		}
	}
	var count int64 = 1
	if entry, ok := f.data.Load(key); ok {
		ce := entry.(*cacheEntry)
		if !ce.isExpired() {
			if c, ok := ce.value.(int64); ok {
				count = c + 1
			}
		}
	}
	f.data.Store(key, &cacheEntry{value: count, expireAt: time.Time{}})
	return count, nil
}

func (f *FallbackCacheManager) Expire(ctx context.Context, key string, ttlSeconds int64) error {
	if f.IsRedisAvailable() {
		_, err := g.Redis().Expire(ctx, key, ttlSeconds)
		if err != nil {
			glog.Warningf(ctx, "Redis Expire失败，降级到内存: %v", err)
			f.MarkRedisUnavailable()
		} else {
			return nil
		}
	}
	if entry, ok := f.data.Load(key); ok {
		ce := entry.(*cacheEntry)
		ce.expireAt = time.Now().Add(time.Duration(ttlSeconds) * time.Second)
		f.data.Store(key, ce)
	}
	return nil
}

func (f *FallbackCacheManager) GetKeysByPrefix(ctx context.Context, prefix string) []string {
	if f.IsRedisAvailable() {
		keys, err := g.Redis().Keys(ctx, prefix+"*")
		if err != nil {
			glog.Warningf(ctx, "Redis Keys失败，降级到内存: %v", err)
			f.MarkRedisUnavailable()
		} else {
			return keys
		}
	}
	var result []string
	f.data.Range(func(key, value interface{}) bool {
		ks := key.(string)
		if len(ks) >= len(prefix) && ks[:len(prefix)] == prefix {
			ce := value.(*cacheEntry)
			if !ce.isExpired() {
				result = append(result, ks)
			}
		}
		return true
	})
	return result
}
