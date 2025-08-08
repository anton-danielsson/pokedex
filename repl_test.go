package main

import (
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "  hello   wOrld  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "  hello  world  FOO",
			expected: []string{"hello", "world", "foo"},
		},
		{
			input:    "",
			expected: []string{},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)
		if len(actual) != len(c.expected) {
			t.Errorf("Size different %v, %v", len(actual), len(c.expected))
		}
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Errorf("Word different '%v', '%v'", word, expectedWord)
			}
		}
	}
}
