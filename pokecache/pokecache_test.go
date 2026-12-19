package pokecache

import (
	"testing"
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

	pokeCache := NewCache()

	for _, c := range cases {
		pokeCache.Add(c.keyInput, c.valueInput)
		actual, ok := pokeCache.cache[c.keyInput]

		if !ok {
			t.Errorf("Missing Value Error: %v missing from cache", c.keyInput)
		}

		expected := string(c.expected)
		act := string(actual)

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

	pokeCache := NewCache()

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
