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
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		// add more cases here
		{
			input:    "Go is Awesome",
			expected: []string{"go", "is", "awesome"},
		},
		{
			input:    "   Multiple   spaces   ",
			expected: []string{"multiple", "spaces"},
		},
		{
			input:    "Mixed CASE Input",
			expected: []string{"mixed", "case", "input"},
		},
		{
			input:    "Special!@#Characters$%^",
			expected: []string{"special!@#characters$%^"},
		},
		{
			input:    " hello ",
			expected: []string{"hello"},
		},
		{
			input:    "   ",
			expected: []string{},
		},
	}
	for _, c := range cases {
		actual := cleanInput(c.input)
		// Check the length of the actual slice
		// if they don't match, use t.Errorf and continue to the next case
		if len(actual) != len(c.expected) {
			t.Errorf("cleanInput(%q) = %q, want %q", c.input, actual, c.expected)
			continue
		}
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			// Check each word in the slice
			// if they don't match, use t.Errorf to print an error message
			// and fail the test
			if word != expectedWord {
				t.Errorf("cleanInput(%q) = %q, want %q", c.input, word, expectedWord)
			}
		}
	}
}
