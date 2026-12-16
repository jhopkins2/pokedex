package main

import "testing"

func TestCleanInput(t *testing.T){
	cases := []struct {
		input string
		expected []string
	}{
		{
			input: "    hello  world   ",
			expected: []string{"hello", "world"},
		},
		{
			input: "My name is Michael J. Caboose",
			expected: []string{"my", "name", "is", "michael", "j.", "caboose"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)

		if len(actual) != len(c.expected) {
			t.Errorf("Error: Missing Words; Expected: %v. Actual %v", c.expected, actual)
			continue
		}

		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			
			if word != expectedWord {
				t.Errorf("Error: Mismatched Words; Expected: %s. Actual %s", expectedWord, word)
			}
		}
	}
}
