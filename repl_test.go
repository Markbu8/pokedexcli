package main

import (
	"testing"
)

func TestCleanInput(t *testing.T) {
	tests := []struct {
		input    string
		expected []string
	}{
		{"  Hello World  ", []string{"hello", "world"}},
		{"GoLang is Great!", []string{"golang", "is", "great!"}},
		{"   Multiple   Spaces   ", []string{"multiple", "spaces"}},
	}

	for _, test := range tests {
		result := cleanInput(test.input)
		if !equalSlices(result, test.expected) {
			t.Errorf("CleanInput(%q) = %v; want %v", test.input, result, test.expected)
		}
	}
}

func equalSlices(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
