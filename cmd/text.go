package cmd

import (
	"errors"
	"io"
	"strings"
)

var errEmptyStdin = errors.New("no text was piped in")

// textOrStdin returns value, or everything read from stdin if value is "-".
// Blank input is an error, so that a failed command feeding the pipe cannot
// pass for deliberately empty text.
func textOrStdin(value string, stdin io.Reader) (string, error) {
	if value != "-" {
		return value, nil
	}
	raw, err := io.ReadAll(stdin)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(string(raw)) == "" {
		return "", errEmptyStdin
	}
	return string(raw), nil
}
