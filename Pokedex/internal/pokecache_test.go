package pokecache

import ("testing"
		"time")

func TestCacheAddAndGet(t *testing.T) {
	cache := NewCache(5)
	if cache.cache == nil {
		t.Fatalf("Expected cache map to be initialized")
	}
	key := "pikachu"
	value := []byte{1, 2, 3, 4, 5}

	cache.Add(key, value)

	_, exists := cache.Get(key)
	if !exists {
		t.Fatalf("Expected key %s to exist in cache", key)
	}
}

func TestReapLoop(t *testing.T) {
	const baseTime = 5 * time.Millisecond
	const waitTime = baseTime + 5*time.Millisecond
	cache := NewCache(baseTime)
	cache.Add("https://example.com", []byte("testdata"))

	_, ok := cache.Get("https://example.com")
	if !ok {
		t.Errorf("expected to find key")
		return
	}

	time.Sleep(waitTime)

	_, ok = cache.Get("https://example.com")
	if ok {
		t.Errorf("expected to not find key")
		return
	}
}