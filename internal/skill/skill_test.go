package skill

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// contentHash is the SHA-256 of SKILL.md at the current Version.
const contentHash = "49d0087dbe2b238abe0446e640efb15bfc3c111de0a4e23fe7f8dbb369f3ffa2"

func normalized() []byte {
	return bytes.ReplaceAll(content, []byte("\r\n"), []byte("\n"))
}

func TestContent_ChangeRequiresNewVersion(t *testing.T) {
	got := fmt.Sprintf("%x", sha256.Sum256(normalized()))
	if got != contentHash {
		t.Errorf("SKILL.md changed: raise Version (now %d) in skill.go and SKILL.md, then set contentHash to %s", Version, got)
	}
}

func TestContent_StatesVersion(t *testing.T) {
	for _, want := range []string{
		fmt.Sprintf("\n  version: \"%d\"\n", Version),
		fmt.Sprintf("\ntaskr skill check %d\n", Version),
	} {
		if !strings.Contains(string(normalized()), want) {
			t.Errorf("SKILL.md does not contain %q", want)
		}
	}
}

func exists(t *testing.T, path string) bool {
	t.Helper()
	_, err := os.Stat(path)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return err == nil
}

func assertInstalled(t *testing.T, path string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, content) {
		t.Errorf("%s does not match the built-in skill", path)
	}
}

func TestInstall_DefaultWritesClaudeOnly(t *testing.T) {
	dir := t.TempDir()

	paths, err := Install(dir, false)
	if err != nil {
		t.Fatal(err)
	}

	if len(paths) != 1 || paths[0] != claudePath {
		t.Errorf("got paths %v, want only %s", paths, claudePath)
	}
	assertInstalled(t, filepath.Join(dir, claudePath))
	if exists(t, filepath.Join(dir, ".agents")) {
		t.Error(".agents was created without the flag")
	}
}

func TestInstall_AgentsWritesBoth(t *testing.T) {
	dir := t.TempDir()

	if _, err := Install(dir, true); err != nil {
		t.Fatal(err)
	}

	assertInstalled(t, filepath.Join(dir, claudePath))
	assertInstalled(t, filepath.Join(dir, agentsPath))
}

func TestInstall_OverwritesEveryExistingCopy(t *testing.T) {
	dir := t.TempDir()
	if _, err := Install(dir, true); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{claudePath, agentsPath} {
		if err := os.WriteFile(filepath.Join(dir, p), []byte("edited"), 0644); err != nil {
			t.Fatal(err)
		}
	}

	if _, err := Install(dir, false); err != nil {
		t.Fatal(err)
	}

	assertInstalled(t, filepath.Join(dir, claudePath))
	assertInstalled(t, filepath.Join(dir, agentsPath))
}

func TestCheck(t *testing.T) {
	if err := Check(Version); err != nil {
		t.Errorf("matching version: unexpected error %v", err)
	}

	for _, tc := range []struct {
		installed int
		fix       string
	}{
		{Version - 1, "run `taskr skill install`"},
		{Version + 1, "update taskr"},
	} {
		err := Check(tc.installed)
		var mismatch *ErrVersionMismatch
		if !errors.As(err, &mismatch) {
			t.Errorf("version %d: got %v, want ErrVersionMismatch", tc.installed, err)
			continue
		}
		if !strings.Contains(err.Error(), tc.fix) {
			t.Errorf("version %d: %q does not suggest %q", tc.installed, err, tc.fix)
		}
	}
}
