package main

import "testing"

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    " this is    awesome",
			expected: []string{"this", "is", "awesome"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)
		if len(actual) != len(c.expected) {
			t.Errorf("Length of actual did not match expected slice")
			continue
		}
		for i := range actual {
			if actual[i] != c.expected[i] {
				t.Errorf("actual did not match the expected")
			}
		}
	}
}
