package pokecache

import (
	"testing"
	"time"
)

func TestAdd(t *testing.T) {
	cases := []struct {
		keyInput string
		valueInput []byte
		expected []byte
	}{
		{
			keyInput: "blarg",
			valueInput: []byte("Caboose"),
			expected: []byte("Caboose"),
		},
		{
			keyInput: "Michael",
			valueInput: []byte("Caboose"),
			expected: []byte("Caboose"),
		},
		{
			keyInput: "spider",
			valueInput: []byte("blue"),
			expected: []byte("blue"),
		},
		{
			keyInput: "blarg",
			valueInput: []byte("wortwort"),
			expected: []byte("wortwort"),
		},
	}
	interval := 10 * time.Second

	pokeCache := NewCache(interval)

	for _, c := range cases {
		pokeCache.Add(c.keyInput, c.valueInput)
		actual, ok := pokeCache.cache[c.keyInput]

		if !ok {
			t.Errorf("Missing Value Error: %v missing from cache", c.keyInput)
		}

		expected := string(c.expected)
		act := string(actual.val)

		if expected != act {
			t.Errorf("Mismatch Value Error: Expected value %v, Actual value %v", c.expected, actual)
		}
	}
}

func TestGet(t *testing.T) {
	cases := []struct{
		input []string
		expected string
	}{
		{
			input: []string{"hello", "world"},
			expected: "world",
		},
		{
			input: []string{"blarg", "caboose"},
			expected: "caboose",
		},
		{
			input: []string{"blue", "spider"},
			expected: "spider",
		},
	}

	interval := 10 * time.Second

	pokeCache := NewCache(interval)

	for _, c := range cases {
		pokeCache.Add(c.input[0], []byte(c.input[1]))
		
		actual, ok := pokeCache.Get(c.input[0])
		if !ok {
			t.Errorf("Missing Value Error: %s missing from cache", c.input[0])
		}

		act := string(actual)

		if c.expected != act {
			t.Errorf("Mismatch Value Error: Expected value %s, Actual Value %s", c.expected, act)
		}

	}
}

func TestCacheExist(t *testing.T) {
	cases := []struct{
		input []string
		wait time.Duration
		expected bool
	}{
		{
			input: []string{"blarg", "caboose"},
			wait: 1 * time.Second,
			expected: true,
		},
	}

	interval := 10 * time.Second

	pokeCache := NewCache(interval)

	for _, c := range cases {
		pokeCache.Add(c.input[0], []byte(c.input[1]))

		time.Sleep(c.wait)

		_, ok := pokeCache.Get(c.input[0])

		if ok != c.expected {
			t.Errorf("Missing Cache Value Error: %s, %s missing", c.input[0], c.input[1])
		}
	}
}

func TestCacheNotExist(t *testing.T) {
	cases := []struct{
		input []string
		wait time.Duration
		expected bool
	}{
		{
			input: []string{"blarg", "caboose"},
			wait: 5 * time.Second,
			expected: false,
		},
	}

	interval := 2 * time.Second

	pokeCache := NewCache(interval)

	for _, c := range cases {
		pokeCache.Add(c.input[0], []byte(c.input[1]))

		time.Sleep(c.wait)

		_, ok := pokeCache.Get(c.input[0])

		if ok != c.expected {
			t.Errorf("Cache Error: Cache failed to reap")
		}
	}
}
