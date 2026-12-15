package pokecache

import (
	"bytes"
	"testing"
)

func TestNewCache(t *testing.T) {
	cache := NewCache()
	if cache == nil {
		t.Errorf("Cache is nil")
	}
	if cache.requestCache == nil {
		t.Error("Cache not Initialized")
	}
	if len(cache.requestCache) != 0 {
		t.Error("Initialized Cache not empty")
	}
}

func TestRoundTrip(t *testing.T) {
	cases := []struct {
		key      string
		value    []byte
		expected []byte
	}{
		{
			key:      "a",
			value:    []byte("hello"),
			expected: []byte("hello"),
		},
		{
			key:      "empty",
			value:    []byte{},
			expected: []byte{},
		},
	}

	for _, c := range cases {
		cache := NewCache()
		cache.Add(c.key, c.value)
		outValue, ok := cache.Get(c.key)

		t.Logf("Key: %s\n", c.key)
		t.Logf("Expected value: %s\n", string(c.value))
		t.Logf("Actual valued: %s\n", string(c.expected))

		if !ok {
			t.Errorf("Unable to get value from key %s", c.key)
		}

		if !bytes.Equal(c.expected, outValue) {
			t.Errorf("Expected value %s does not match actual value %s", string(c.value), string(outValue))
		}
	}
}

func TestMissingKey(t *testing.T) {
	cache := NewCache()
	val, ok := cache.Get("nil")
	if ok {
		t.Errorf("Expected key to be missing, but found %s", string(val))
	}
}

func TestOverride(t *testing.T) {
	cache := NewCache()
	cache.Add("key", []byte("first"))
	cache.Add("key", []byte("second"))

	val, ok := cache.Get("key")
	if !ok {
		t.Errorf("Expected value for key %s", "key")
	}

	if !bytes.Equal(val, []byte("second")) {
		t.Errorf("Expected value to be %s but got %s instead", "second", string(val))
	}
}
