package cache

import (
	"context"
	"testing"
)

func TestInMemoryCacheOverwriteKeepsSnapshot(t *testing.T) {
	ctx := context.Background()
	store := NewInMemoryCache(1, 60, true)
	if err := store.Put(ctx, "key", "first"); err != nil {
		t.Fatal(err)
	}
	first := readCacheItem(t, store, ctx, "key")
	expiration := first.expiration
	if err := store.Put(ctx, "key", "second"); err != nil {
		t.Fatal(err)
	}
	latest := readCacheItem(t, store, ctx, "key")
	if first.GetValue() != "first" || first.expiration != expiration {
		t.Fatal("overwrite changed the previous cache entry")
	}
	if latest == first || latest.GetValue() != "second" {
		t.Fatal("lookup did not return the replacement cache entry")
	}
}

func TestInMemoryCacheConcurrentSnapshots(t *testing.T) {
	const writes = 1000
	ctx := context.Background()
	store := NewInMemoryCache(1, 60, true)
	if err := store.Put(ctx, "key", 0); err != nil {
		t.Fatal(err)
	}
	first := readCacheItem(t, store, ctx, "key")
	start, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		<-start
		for i := 1; i <= writes; i++ {
			if err := store.Put(ctx, "key", i); err != nil {
				t.Error(err)
				return
			}
		}
	}()
	defer func() { <-done }()
	close(start)

	for range writes {
		if first.GetValue() != 0 {
			t.Fatal("concurrent write changed the held snapshot")
		}
		item := readCacheItem(t, store, ctx, "key")
		if value, ok := item.GetValue().(int); !ok || value < 0 || value > writes || item.CheckExpired() {
			t.Fatal("invalid cache snapshot")
		}
	}
}

func readCacheItem(t *testing.T, store *InMemoryCache, ctx context.Context, key string) *Item {
	t.Helper()
	value, err := store.Get(ctx, key)
	if err != nil {
		t.Fatal(err)
	}
	item, ok := value.(*Item)
	if !ok || item == nil {
		t.Fatal("expected a cache entry")
	}
	return item
}
