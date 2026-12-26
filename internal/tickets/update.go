package tickets

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var ErrInvalidPriority = errors.New("priority must be 0-3")
var ErrInvalidMode = errors.New("mode must be afk or hitl")
var ErrBodyAndAppend = errors.New("body and append cannot be used together")
var ErrEmptyAppend = errors.New("text to append is empty")

type UpdateOptions struct {
	Title    *string
	Priority *int
	Mode     *string
	Tags     []string
	Body     *string // replaces the body
	Append   *string // added after the existing body; excludes Body
}

func Update(dir, partialID string, opts UpdateOptions) error {
	if opts.Append != nil {
		if opts.Body != nil {
			return ErrBodyAndAppend
		}
		if strings.TrimSpace(*opts.Append) == "" {
			return ErrEmptyAppend
		}
	}

	ticketsDir := filepath.Join(dir, ".tickets")
	archiveDir := filepath.Join(ticketsDir, "archive")

	path, err := resolveID(partialID, ticketsDir, archiveDir)
	if err != nil {
		return err
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	fm, body, err := parseFrontmatter(raw)
	if err != nil {
		return err
	}

	if opts.Title != nil {
		fm["title"] = *opts.Title
	}

	if opts.Priority != nil {
		if *opts.Priority < 0 || *opts.Priority > 3 {
			return ErrInvalidPriority
		}
		fm["priority"] = *opts.Priority
	}

	if opts.Mode != nil {
		if *opts.Mode != "afk" && *opts.Mode != "hitl" {
			return ErrInvalidMode
		}
		fm["mode"] = *opts.Mode
	}

	if opts.Tags != nil {
		fm["tags"] = opts.Tags
	}

	if opts.Body != nil {
		body = *opts.Body
	}

	if opts.Append != nil {
		body = appendText(body, *opts.Append)
	}

	fm["updated"] = time.Now().UTC().Format(time.RFC3339)

	return writeTicket(path, fm, body)
}

// appendText adds text after body, separated by a blank line. Both are kept
// exactly as given.
func appendText(body, text string) string {
	switch {
	case body == "" || strings.HasSuffix(body, "\n\n"):
		return body + text
	case strings.HasSuffix(body, "\n"):
		return body + "\n" + text
	default:
		return body + "\n\n" + text
	}
}
