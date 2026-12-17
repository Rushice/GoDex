package pokecache

import (
	"bytes"
	"sync"
	"testing"
	"time"
)

// Long enough that nothing gets reaped during a normal test.
const testInterval = 5 * time.Minute

func TestNewCache(t *testing.T) {
	cache := NewCache(testInterval)
	if cache == nil {
		t.Fatal("Cache is nil")
	}
	defer cache.Stop()

	if cache.requestCache == nil {
		t.Error("Cache not initialized")
	}
	if len(cache.requestCache) != 0 {
		t.Error("Initialized cache not empty")
	}
	if cache.done == nil {
		t.Error("done channel not initialized")
	}
}

func TestRoundTrip(t *testing.T) {
	cases := []struct {
		name     string
		key      string
		value    []byte
		expected []byte
	}{
		{
			name:     "simple value",
			key:      "a",
			value:    []byte("hello"),
			expected: []byte("hello"),
		},
		{
			name:     "empty value",
			key:      "empty",
			value:    []byte{},
			expected: []byte{},
		},
		{
			name:     "url key",
			key:      "https://pokeapi.co/api/v2/location-area?offset=20&limit=20",
			value:    []byte(`{"count":1}`),
			expected: []byte(`{"count":1}`),
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cache := NewCache(testInterval)
			defer cache.Stop()

			cache.Add(c.key, c.value)
			outValue, ok := cache.Get(c.key)

			t.Logf("Key: %s", c.key)
			t.Logf("Expected value: %q", c.expected)
			t.Logf("Actual value: %q", outValue)

			if !ok {
				t.Fatalf("Unable to get value for key %s", c.key)
			}
			if !bytes.Equal(c.expected, outValue) {
				t.Errorf("Expected value %q does not match actual value %q", c.expected, outValue)
			}
		})
	}
}

func TestMissingKey(t *testing.T) {
	cache := NewCache(testInterval)
	defer cache.Stop()

	val, ok := cache.Get("never-added")
	if ok {
		t.Errorf("Expected key to be missing, but found %q", val)
	}
}

func TestOverride(t *testing.T) {
	cache := NewCache(testInterval)
	defer cache.Stop()

	cache.Add("key", []byte("first"))
	cache.Add("key", []byte("second"))

	val, ok := cache.Get("key")
	if !ok {
		t.Fatalf("Expected value for key %s", "key")
	}
	if !bytes.Equal(val, []byte("second")) {
		t.Errorf("Expected value to be %q but got %q instead", "second", val)
	}
}

func TestReapLoop(t *testing.T) {
	const interval = 10 * time.Millisecond

	cache := NewCache(interval)
	defer cache.Stop()

	cache.Add("key", []byte("data"))

	// Right after adding, the entry should still be there.
	if _, ok := cache.Get("key"); !ok {
		t.Fatal("Expected key to exist right after Add")
	}

	// An entry is removed on the first tick where its age > interval,
	// which can take up to two ticks. Wait well past that.
	time.Sleep(5 * interval)

	if val, ok := cache.Get("key"); ok {
		t.Errorf("Expected key to be reaped, but found %q", val)
	}
}

func TestReapKeepsFreshEntries(t *testing.T) {
	const interval = 50 * time.Millisecond

	cache := NewCache(interval)
	defer cache.Stop()

	cache.Add("key", []byte("data"))

	// Shorter than the interval, so the entry must not be reaped yet.
	time.Sleep(interval / 5)

	if _, ok := cache.Get("key"); !ok {
		t.Error("Entry was reaped before it was older than the interval")
	}
}

func TestStop(t *testing.T) {
	const interval = 10 * time.Millisecond

	cache := NewCache(interval)
	cache.Add("key", []byte("data"))
	cache.Stop()

	// After Stop, reaping stops, but Add and Get should keep working.
	time.Sleep(5 * interval)

	if _, ok := cache.Get("key"); !ok {
		t.Error("Expected entry to survive after Stop, since reaping has stopped")
	}

	cache.Add("other", []byte("more"))
	if _, ok := cache.Get("other"); !ok {
		t.Error("Add/Get should still work after Stop")
	}
}

func TestConcurrentAccess(t *testing.T) {
	cache := NewCache(time.Millisecond)
	defer cache.Stop()

	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			cache.Add("key", []byte("data"))
		}()
		go func() {
			defer wg.Done()
			cache.Get("key")
		}()
	}
	wg.Wait()
}
