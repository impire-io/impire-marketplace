package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// marketplace writes a marketplace into a fresh directory listing one
// solution, notes, whose manifest is the fixture named, and answers the root.
func marketplace(t *testing.T, fixture string) string {
	t.Helper()
	root := t.TempDir()
	manifest, err := os.ReadFile(filepath.Join("testdata", fixture))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "notes"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "notes", "manifest.json"), manifest, 0o644); err != nil {
		t.Fatal(err)
	}
	list := `{"name": "fixture", "display": "Fixture", "solutions": [{"name": "notes", "path": "notes/manifest.json"}]}`
	if err := os.WriteFile(filepath.Join(root, "marketplace.json"), []byte(list), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestAManifestWithNoGrammarFailsTheCheckNamingGrammar(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run(marketplace(t, "no-grammar.json"), &stdout, &stderr); code != 1 {
		t.Fatalf("exit %d, want 1; stdout %q", code, stdout.String())
	}
	got := stderr.String()
	if !strings.HasPrefix(got, "solution notes: notes/manifest.json: grammar: ") {
		t.Fatalf("refusal %q does not name the solution, its manifest and `grammar`", got)
	}
}

func TestAManifestInGrammarOnePassesTheCheck(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run(marketplace(t, "grammar-1.json"), &stdout, &stderr); code != 0 {
		t.Fatalf("exit %d, want 0; stderr %q", code, stderr.String())
	}
	if got := stdout.String(); got != "manifests ok: 1 checked\n" {
		t.Fatalf("stdout %q", got)
	}
}

func TestAListedManifestThatIsNotThereFailsTheCheck(t *testing.T) {
	root := marketplace(t, "grammar-1.json")
	if err := os.Remove(filepath.Join(root, "notes", "manifest.json")); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if code := run(root, &stdout, &stderr); code != 1 {
		t.Fatalf("exit %d, want 1", code)
	}
	if !strings.HasPrefix(stderr.String(), "solution notes: notes/manifest.json: ") {
		t.Fatalf("refusal %q does not name the solution and its manifest", stderr.String())
	}
}

// The repository's own list is what the job checks on every pull request.
func TestTheRepositorysOwnListPassesTheCheck(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run(filepath.Join("..", ".."), &stdout, &stderr); code != 0 {
		t.Fatalf("exit %d, want 0; stderr %q", code, stderr.String())
	}
}
