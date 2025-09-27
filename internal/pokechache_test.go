package internal

import (
	"testing"
	"time"
)

func TestCache(t *testing.T) {
	c := NewCache(1 * time.Millisecond)
	c.Add("key1", []byte("key1"))

	value1, ok := c.Get("key1")
	if !ok || string(value1) != "key1" {
		t.Errorf("cannot Add to cache")
	}
}
