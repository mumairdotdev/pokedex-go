package main

import "testing"

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{input: "hello world ", expected: []string{"hello", "world"}},
		{input: "world", expected: []string{"world"}},
		{input: "  hello   world  ", expected: []string{"hello", "world"}},
		{input: " HEllO World ", expected: []string{"HEllO", "World"}},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)
		if len(actual) != len(c.expected) {
			t.Errorf("cleanInput(%q) = %v; want %v", c.input, actual, c.expected)
			continue
		}
		for i := range actual {
			if actual[i] != c.expected[i] {
				t.Errorf("cleanInput(%q) = %v; want %v", c.input, actual, c.expected)
				break
			}
		}
	}
}
