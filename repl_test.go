package main

import (
	"fmt"
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    " hello world ",
			expected: []string{"hello", "world"},
		},
		{
			input:    " a b c ",
			expected: []string{"a", "b", "c"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)
		println()
		fmt.Printf("Expected: %#v\n", c.expected)
		fmt.Printf("Actual: %#v\n", actual)

		if len(actual) != len(c.expected) {
			t.Errorf("Expected length %d does not match actual length %d", len(c.expected), len(actual))
			continue
		}
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]

			if word != expectedWord {
				t.Errorf("Expected word does not match actual word")
				continue
			}
		}
	}
}
