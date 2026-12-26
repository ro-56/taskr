package cmd

import (
	"errors"
	"strings"
	"testing"
)

func TestTextOrStdin(t *testing.T) {
	for _, tc := range []struct {
		name, value, stdin, want string
		err                      error
	}{
		{"plain value ignores stdin", "text", "piped", "text", nil},
		{"empty value is allowed", "", "piped", "", nil},
		{"dash reads stdin unchanged", "-", "a `b` $c\n\nd\n", "a `b` $c\n\nd\n", nil},
		{"empty stdin", "-", "", "", errEmptyStdin},
		{"blank stdin", "-", " \n", "", errEmptyStdin},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := textOrStdin(tc.value, strings.NewReader(tc.stdin))
			if !errors.Is(err, tc.err) {
				t.Fatalf("got error %v, want %v", err, tc.err)
			}
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}
