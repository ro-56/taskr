package tickets_test

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/ro-56/taskr/internal/tickets"
)

func TestAdd_IDFormat(t *testing.T) {
	dir := t.TempDir()
	id := setupTicket(t, dir, tickets.AddOptions{Title: "Fix login bug"})

	if !regexp.MustCompile(`^TKT-[0-9a-z]{10}$`).MatchString(id) {
		t.Errorf("id %q is not TKT- followed by 10 lowercase letters or digits", id)
	}
}

func TestAdd_IDsSortByCreationTime(t *testing.T) {
	dir := t.TempDir()
	first := setupTicket(t, dir, tickets.AddOptions{Title: "First"})
	time.Sleep(2 * time.Millisecond)
	second, err := tickets.Add(dir, tickets.AddOptions{Title: "Second"})
	if err != nil {
		t.Fatal(err)
	}

	if first >= second {
		t.Errorf("expected %q to sort before %q", first, second)
	}
}

func TestAdd_LeavesConfigUntouched(t *testing.T) {
	dir := t.TempDir()
	tickets.Init(dir, "TKT")
	// a config from a version that kept a counter
	path := filepath.Join(dir, ".tickets", "config.json")
	want := `{"prefix":"TKT","next_id":7}`
	if err := os.WriteFile(path, []byte(want), 0644); err != nil {
		t.Fatal(err)
	}

	if _, err := tickets.Add(dir, tickets.AddOptions{Title: "A"}); err != nil {
		t.Fatal(err)
	}

	got, _ := os.ReadFile(path)
	if string(got) != want {
		t.Errorf("config.json changed: got %s, want %s", got, want)
	}
}

func TestAdd_Parallel(t *testing.T) {
	dir := t.TempDir()
	tickets.Init(dir, "TKT")

	const n = 200
	ids := make([]string, n)
	errs := make([]error, n)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			ids[i], errs[i] = tickets.Add(dir, tickets.AddOptions{Title: fmt.Sprintf("ticket %d", i)})
		}()
	}
	close(start)
	wg.Wait()

	seen := map[string]bool{}
	for i, id := range ids {
		if errs[i] != nil {
			t.Fatalf("add %d failed: %v", i, errs[i])
		}
		if seen[id] {
			t.Errorf("id %s returned twice", id)
		}
		seen[id] = true
		fm := readFrontmatter(t, filepath.Join(dir, ".tickets", id+".md"))
		if want := fmt.Sprintf("ticket %d", i); fm["title"] != want || fm["id"] != id {
			t.Errorf("%s: got id %v, title %v, want title %q", id, fm["id"], fm["title"], want)
		}
	}
}

func TestAdd_CreatesTicketFile(t *testing.T) {
	dir := t.TempDir()
	if err := tickets.Init(dir, "TKT"); err != nil {
		t.Fatal(err)
	}

	id, err := tickets.Add(dir, tickets.AddOptions{Title: "Fix login bug"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	path := filepath.Join(dir, ".tickets", id+".md")
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Errorf("expected ticket file at %s", path)
	}
}

func TestAdd_FrontmatterFields(t *testing.T) {
	dir := t.TempDir()
	if err := tickets.Init(dir, "TKT"); err != nil {
		t.Fatal(err)
	}

	p := 1
	id, err := tickets.Add(dir, tickets.AddOptions{
		Title:    "Fix login bug",
		Type:     "bug",
		Priority: &p,
		Mode:     "afk",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	fm := readFrontmatter(t, filepath.Join(dir, ".tickets", id+".md"))

	checks := map[string]string{
		"id":     id,
		"title":  "Fix login bug",
		"status": "open",
		"type":   "bug",
		"mode":   "afk",
	}
	for field, want := range checks {
		if got := fmt.Sprint(fm[field]); got != want {
			t.Errorf("field %q: got %q, want %q", field, got, want)
		}
	}
	if got := fmt.Sprint(fm["priority"]); got != "1" {
		t.Errorf("priority: got %q, want %q", got, "1")
	}
}

func TestAdd_Defaults(t *testing.T) {
	dir := t.TempDir()
	if err := tickets.Init(dir, "TKT"); err != nil {
		t.Fatal(err)
	}

	id, err := tickets.Add(dir, tickets.AddOptions{Title: "Default ticket"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	fm := readFrontmatter(t, filepath.Join(dir, ".tickets", id+".md"))

	if got := fmt.Sprint(fm["type"]); got != "task" {
		t.Errorf("default type: got %q, want %q", got, "task")
	}
	if got := fmt.Sprint(fm["priority"]); got != "2" {
		t.Errorf("default priority: got %q, want %q", got, "2")
	}
	if got := fmt.Sprint(fm["mode"]); got != "hitl" {
		t.Errorf("default mode: got %q, want %q", got, "hitl")
	}
}

func TestAdd_Timestamps(t *testing.T) {
	dir := t.TempDir()
	if err := tickets.Init(dir, "TKT"); err != nil {
		t.Fatal(err)
	}

	before := time.Now().UTC().Truncate(time.Second)
	id, err := tickets.Add(dir, tickets.AddOptions{Title: "ts test"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	after := time.Now().UTC().Add(time.Second)

	fm := readFrontmatter(t, filepath.Join(dir, ".tickets", id+".md"))
	for _, field := range []string{"created", "updated"} {
		raw, ok := fm[field].(string)
		if !ok || raw == "" {
			t.Errorf("field %q missing or empty", field)
			continue
		}
		ts, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			t.Errorf("field %q not a valid RFC3339 timestamp: %v", field, err)
			continue
		}
		if ts.Before(before) || ts.After(after) {
			t.Errorf("field %q timestamp %v out of range [%v, %v]", field, ts, before, after)
		}
	}
}

func TestAdd_EmptyDepsAndLinks(t *testing.T) {
	dir := t.TempDir()
	if err := tickets.Init(dir, "TKT"); err != nil {
		t.Fatal(err)
	}

	id, err := tickets.Add(dir, tickets.AddOptions{Title: "deps test"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	fm := readFrontmatter(t, filepath.Join(dir, ".tickets", id+".md"))
	for _, field := range []string{"dependencies", "links"} {
		val, ok := fm[field]
		if !ok {
			t.Errorf("field %q missing", field)
			continue
		}
		slice, ok := val.([]any)
		if !ok || len(slice) != 0 {
			t.Errorf("field %q: want empty list, got %v", field, val)
		}
	}
}

func TestAdd_Tags(t *testing.T) {
	dir := t.TempDir()
	if err := tickets.Init(dir, "TKT"); err != nil {
		t.Fatal(err)
	}

	id, err := tickets.Add(dir, tickets.AddOptions{
		Title: "tagged ticket",
		Tags:  []string{"auth", "backend"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	fm := readFrontmatter(t, filepath.Join(dir, ".tickets", id+".md"))
	tags, ok := fm["tags"].([]any)
	if !ok {
		t.Fatalf("tags field is not a list: %v", fm["tags"])
	}
	if len(tags) != 2 || fmt.Sprint(tags[0]) != "auth" || fmt.Sprint(tags[1]) != "backend" {
		t.Errorf("tags: got %v, want [auth backend]", tags)
	}
}

func TestAdd_PriorityCritical(t *testing.T) {
	dir := t.TempDir()
	if err := tickets.Init(dir, "TKT"); err != nil {
		t.Fatal(err)
	}

	p := 0 // critical
	id, err := tickets.Add(dir, tickets.AddOptions{Title: "critical ticket", Priority: &p})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	fm := readFrontmatter(t, filepath.Join(dir, ".tickets", id+".md"))
	if got := fmt.Sprint(fm["priority"]); got != "0" {
		t.Errorf("priority: got %q, want %q", got, "0")
	}
}

func TestAdd_Body(t *testing.T) {
	dir := t.TempDir()
	if err := tickets.Init(dir, "TKT"); err != nil {
		t.Fatal(err)
	}

	id, err := tickets.Add(dir, tickets.AddOptions{Title: "body ticket", Body: "## Description\n\ndetails here"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	result, _ := tickets.Show(dir, id)
	if got := result.Body; got != "## Description\n\ndetails here" {
		t.Errorf("body: got %q, want %q", got, "## Description\n\ndetails here")
	}
}

func TestAdd_NoBody(t *testing.T) {
	dir := t.TempDir()
	if err := tickets.Init(dir, "TKT"); err != nil {
		t.Fatal(err)
	}

	id, err := tickets.Add(dir, tickets.AddOptions{Title: "no body ticket"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	result, _ := tickets.Show(dir, id)
	if got := result.Body; got != "" {
		t.Errorf("body should be empty, got %q", got)
	}
}

func TestAdd_NotInitialized(t *testing.T) {
	dir := t.TempDir()

	_, err := tickets.Add(dir, tickets.AddOptions{Title: "Fix login bug"})
	if err != tickets.ErrNotInitialized {
		t.Errorf("expected ErrNotInitialized, got %v", err)
	}
}

// readFrontmatter parses YAML frontmatter from a markdown file.
func readFrontmatter(t *testing.T, path string) map[string]any {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("cannot read %s: %v", path, err)
	}
	content := string(raw)
	if !strings.HasPrefix(content, "---\n") {
		t.Fatalf("file does not start with frontmatter: %s", path)
	}
	end := strings.Index(content[4:], "\n---\n")
	if end < 0 {
		t.Fatalf("frontmatter closing delimiter not found in %s", path)
	}
	fmRaw := content[4 : end+4]
	var out map[string]any
	if err := yaml.Unmarshal([]byte(fmRaw), &out); err != nil {
		t.Fatalf("yaml parse error in %s: %v", path, err)
	}
	return out
}
