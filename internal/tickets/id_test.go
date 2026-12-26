package tickets

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCreateTicket_TakenIDsAreSkippedNotOverwritten(t *testing.T) {
	dir := t.TempDir()
	if err := Init(dir, "TKT"); err != nil {
		t.Fatal(err)
	}
	ticketsDir := filepath.Join(dir, ".tickets")
	active := filepath.Join(ticketsDir, "TKT-active.md")
	archived := filepath.Join(ticketsDir, "archive", "TKT-archived.md")
	for _, p := range []string{active, archived} {
		if err := os.WriteFile(p, []byte("original"), 0644); err != nil {
			t.Fatal(err)
		}
	}

	suffixes := []string{"active", "archived", "free"}
	next := func() (string, error) {
		s := suffixes[0]
		suffixes = suffixes[1:]
		return s, nil
	}

	id, err := createTicket(ticketsDir, "TKT", map[string]any{}, "", next)
	if err != nil {
		t.Fatal(err)
	}
	if id != "TKT-free" {
		t.Errorf("id: got %q, want TKT-free", id)
	}
	for _, p := range []string{active, archived} {
		if got, _ := os.ReadFile(p); string(got) != "original" {
			t.Errorf("%s was overwritten: %q", p, got)
		}
	}
}

func TestCreateTicket_GivesUpWhenEveryIDIsTaken(t *testing.T) {
	dir := t.TempDir()
	if err := Init(dir, "TKT"); err != nil {
		t.Fatal(err)
	}
	ticketsDir := filepath.Join(dir, ".tickets")
	next := func() (string, error) { return "same", nil }

	if _, err := createTicket(ticketsDir, "TKT", map[string]any{}, "", next); err != nil {
		t.Fatal(err)
	}
	if _, err := createTicket(ticketsDir, "TKT", map[string]any{}, "", next); err == nil {
		t.Error("expected an error when no unused ID is found")
	}
}
