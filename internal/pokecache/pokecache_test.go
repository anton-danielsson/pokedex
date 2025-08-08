package pokecache

import (
	"testing"
	"time"
)

func TestCreateCache(t *testing.T) {
	interval := 100 * time.Millisecond
	c := NewCache(interval)

	{
		_, found := c.Get("foo")
		if found {
			t.Errorf("Cache should be empty but entry found")
		}
	}

	data := []byte{}
	data = append(data, 1)
	c.Add("foo", data)

	{
		cachedData, found := c.Get("foo")
		if !found {
			t.Errorf("Cache should have foo but not found")
		}
		if len(cachedData) != len(data) {
			t.Errorf("Cache should be empty but data found")
		}
	}

	{
		time.Sleep(interval * 10)
		_, found := c.Get("foo")
		if found {
			t.Errorf("Cache should be empty (evicted)")
		}
	}
}
