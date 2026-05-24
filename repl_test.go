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
			input:    "  hello world  ",
			expected: []string{"hello", "world"},
		},

		{
			input:    "ThIs   TEST   ",
			expected: []string{"this", "test"},
		},

		{
			input:    "ALLCAPS TYPE SHIT",
			expected: []string{"allcaps", "type", "shit"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)
		if len(actual) != len(c.expected) {
			t.Errorf("Got slice len %v, expected %v", actual, c.expected)
			continue
		}

		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Errorf("Cleaned world is different then expected")
				continue
			}
		}
	}
}
