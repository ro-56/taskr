package tickets

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"math/big"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	idTimeLen = 8 // base-36 Unix milliseconds; fits until 2059
	idRandLen = 2
	idLen     = idTimeLen + idRandLen

	maxIDAttempts = 100
)

// newIDSuffix returns the part of a ticket ID after "<prefix>-": the creation
// time in milliseconds followed by random characters, in lowercase base 36.
// It needs no shared state, so parallel processes, worktrees and branches can
// all create tickets, and IDs sort by creation time.
func newIDSuffix() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(36*36))
	if err != nil {
		return "", err
	}
	return base36(time.Now().UnixMilli(), idTimeLen) + base36(n.Int64(), idRandLen), nil
}

func base36(n int64, width int) string {
	s := strconv.FormatInt(n, 36)
	return strings.Repeat("0", max(0, width-len(s))) + s
}

// createTicket sets the ticket's id and writes it to a new file, returning the
// id. An ID that is already taken is never overwritten; another is generated.
func createTicket(ticketsDir, prefix string, fm map[string]any, body string, newSuffix func() (string, error)) (string, error) {
	for range maxIDAttempts {
		suffix, err := newSuffix()
		if err != nil {
			return "", err
		}
		id := prefix + "-" + suffix

		if _, err := os.Stat(filepath.Join(ticketsDir, "archive", id+".md")); err == nil {
			continue
		}

		fm["id"] = id
		content, err := renderTicket(fm, body)
		if err != nil {
			return "", err
		}
		err = writeNewFile(filepath.Join(ticketsDir, id+".md"), content)
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		return id, nil
	}
	return "", fmt.Errorf("could not find an unused ticket ID after %d attempts", maxIDAttempts)
}

// writeNewFile writes content to path, failing with fs.ErrExist if the file
// already exists.
func writeNewFile(path string, content []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return err
	}
	_, err = f.Write(content)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(path)
	}
	return err
}
