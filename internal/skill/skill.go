// Package skill installs the taskr agent skill into a project and checks that
// an installed copy matches the one built into this binary.
package skill

import (
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
)

// Version identifies the text of SKILL.md. It is separate from the taskr
// version so that releases which leave the skill alone need no reinstall.
// Raise it whenever SKILL.md changes, there and here.
const Version = 2

//go:embed SKILL.md
var content []byte

var (
	claudePath = filepath.Join(".claude", "skills", "taskr", "SKILL.md")
	agentsPath = filepath.Join(".agents", "skills", "taskr", "SKILL.md")
)

// ErrVersionMismatch reports that an installed skill is not the one this
// binary was built with.
type ErrVersionMismatch struct {
	Installed int
	Expected  int
}

func (e *ErrVersionMismatch) Error() string {
	if e.Installed < e.Expected {
		return fmt.Sprintf("skill version mismatch: the installed skill is version %d, but this taskr needs version %d\n"+
			"the skill is older: run `taskr skill install` in the project root, then start a new agent session", e.Installed, e.Expected)
	}
	return fmt.Sprintf("skill version mismatch: the installed skill is version %d, but this taskr needs version %d\n"+
		"taskr is older: update taskr to the latest release", e.Installed, e.Expected)
}

// Install writes the skill to .claude/skills under dir, replacing any existing
// copy. It also writes to .agents/skills if agents is set or a copy is already
// there. It returns the written paths, relative to dir.
func Install(dir string, agents bool) ([]string, error) {
	paths := []string{claudePath}
	if !agents {
		_, err := os.Stat(filepath.Join(dir, agentsPath))
		if err != nil && !os.IsNotExist(err) {
			return nil, err
		}
		agents = err == nil
	}
	if agents {
		paths = append(paths, agentsPath)
	}

	for _, p := range paths {
		full := filepath.Join(dir, p)
		if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
			return nil, err
		}
		if err := os.WriteFile(full, content, 0644); err != nil {
			return nil, err
		}
	}
	return paths, nil
}

// Check returns an *ErrVersionMismatch unless installed is the version built
// into this binary.
func Check(installed int) error {
	if installed != Version {
		return &ErrVersionMismatch{Installed: installed, Expected: Version}
	}
	return nil
}
