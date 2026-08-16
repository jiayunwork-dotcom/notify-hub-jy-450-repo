package template

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRenderOK(t *testing.T) {
	// Placeholders are replaced in order; a template without placeholders is returned unchanged.
	got, err := Render("Hello {{name}}, buy {{product}}!", map[string]string{"name": "Go", "product": "NotifyHub"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if want := "Hello Go, buy NotifyHub!"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	plain, err := Render("no placeholders here", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if plain != "no placeholders here" {
		t.Fatalf("got %q, want unchanged", plain)
	}
}

func TestRenderMissingVar(t *testing.T) {
	// Referencing a variable that is not provided must fail and name the missing variable.
	_, err := Render("Hi {{name}} and {{missing}} and {{name}}", map[string]string{"name": "x"})
	if err == nil {
		t.Fatal("want error for missing variable, got nil")
	}
	if !strings.Contains(err.Error(), "missing") {
		t.Fatalf("error should mention the missing variable, got: %v", err)
	}
}

func TestLoadTemplatesErrors(t *testing.T) {
	dir := t.TempDir()

	// An empty file must be rejected.
	empty := filepath.Join(dir, "empty.txt")
	if err := os.WriteFile(empty, []byte("   \n\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadTemplates(empty); err == nil {
		t.Fatal("want error for empty templates file, got nil")
	}

	// A line without '=' must be rejected.
	bad := filepath.Join(dir, "bad.txt")
	if err := os.WriteFile(bad, []byte("welcome=hi\nbroken line\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadTemplates(bad); err == nil {
		t.Fatal("want error for line without '=', got nil")
	}

	// A valid file with BOM and blank lines loads all keys.
	good := filepath.Join(dir, "good.txt")
	content := "\xef\xbb\xbfwelcome=Hello {{name}}\n\nfarewell=bye\n"
	if err := os.WriteFile(good, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	tl, err := LoadTemplates(good)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(tl) != 2 || tl["welcome"] != "Hello {{name}}" || tl["farewell"] != "bye" {
		t.Fatalf("unexpected templates map: %#v", tl)
	}
}
