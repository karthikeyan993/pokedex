package pokecache

import (
	"testing"
	"time"
)

func TestReapLoop(t *testing.T) {
	cache := NewCache(100 * time.Millisecond)

	cache.Add("test-key", []byte("test-value"))

	if val, ok := cache.Get("test-key"); !ok {
		t.Error("expected to find key, but it was not found")
	} else if string(val) != "test-value" {
		t.Errorf("expected 'test-value', got %s", string(val))
	}

	time.Sleep(150 * time.Millisecond)

	if _, ok := cache.Get("test-key"); ok {
		t.Error("expected key to be removed, but it still exists")
	}
}
