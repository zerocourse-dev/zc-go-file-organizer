package organizer

import (
	"errors"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

func TestExtensionRule(t *testing.T) {
	r := NewExtensionRule("images", "jpg", ".PNG")

	cases := []struct {
		name string
		want bool
	}{
		{"photo.jpg", true},
		{"photo.JPG", true},
		{"art.png", true},
		{"art.PnG", true},
		{"notes.txt", false},
		{"jpg", false}, // no extension — "jpg" is the whole name
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := r.Match(c.name); got != c.want {
				t.Fatalf("Match(%q) = %v, want %v", c.name, got, c.want)
			}
		})
	}

	if r.Category() != "images" {
		t.Fatalf("Category() = %q, want %q", r.Category(), "images")
	}
}

func TestPrefixRule(t *testing.T) {
	r := NewPrefixRule("invoices", "invoice-")

	if !r.Match("invoice-2026-01.pdf") {
		t.Fatal("expected prefix match")
	}
	if r.Match("Invoice-2026.pdf") {
		t.Fatal("prefix matching is case-sensitive")
	}
	if r.Match("my-invoice-1.pdf") {
		t.Fatal("prefix means prefix, not substring")
	}
	if r.Category() != "invoices" {
		t.Fatalf("Category() = %q", r.Category())
	}
}

func TestCategorize(t *testing.T) {
	rules := DefaultRules()

	cases := []struct {
		name string
		want string
	}{
		{"photo.jpg", "images"},
		{"paper.PDF", "documents"},
		{"song.flac", "audio"},
		{"main.go", "code"},
		{"invoice-march.xyz", "invoices"}, // prefix rule beats extension fallthrough
		{"mystery.bin", "other"},
		{"README", "other"}, // no extension
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := Categorize(c.name, rules)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != c.want {
				t.Fatalf("Categorize(%q) = %q, want %q", c.name, got, c.want)
			}
		})
	}
}

func TestCategorizeEmptyName(t *testing.T) {
	_, err := Categorize("", DefaultRules())
	if err == nil {
		t.Fatal("expected an error for empty name")
	}
	if !errors.Is(err, ErrEmptyName) {
		t.Fatalf("error must wrap ErrEmptyName, got: %v", err)
	}
}

func TestCategorizeFirstMatchWins(t *testing.T) {
	rules := []Rule{
		NewExtensionRule("first", "dat"),
		NewExtensionRule("second", "dat"),
	}
	got, err := Categorize("x.dat", rules)
	if err != nil {
		t.Fatal(err)
	}
	if got != "first" {
		t.Fatalf("first matching rule must win, got %q", got)
	}
}

// --- BuildPlan -----------------------------------------------------------

func seedDir(t *testing.T, names ...string) string {
	t.Helper()
	dir := t.TempDir()
	for _, n := range names {
		if err := os.WriteFile(filepath.Join(dir, n), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestBuildPlanBasics(t *testing.T) {
	dir := seedDir(t, "a.jpg", "b.pdf", "c.bin")

	plan, err := BuildPlan(dir, DefaultRules())
	if err != nil {
		t.Fatal(err)
	}
	if plan.Dir != dir {
		t.Fatalf("plan.Dir = %q, want %q", plan.Dir, dir)
	}
	if len(plan.Moves) != 3 {
		t.Fatalf("want 3 moves, got %d: %+v", len(plan.Moves), plan.Moves)
	}

	want := map[string]string{
		"a.jpg": filepath.Join(dir, "images", "a.jpg"),
		"b.pdf": filepath.Join(dir, "documents", "b.pdf"),
		"c.bin": filepath.Join(dir, "other", "c.bin"),
	}
	for _, m := range plan.Moves {
		base := filepath.Base(m.From)
		if want[base] != m.To {
			t.Fatalf("move for %q: got To=%q, want %q", base, m.To, want[base])
		}
	}
}

func TestBuildPlanSkipsDirsAndHidden(t *testing.T) {
	dir := seedDir(t, "keep.txt", ".secret")
	if err := os.Mkdir(filepath.Join(dir, "subdir"), 0o755); err != nil {
		t.Fatal(err)
	}

	plan, err := BuildPlan(dir, DefaultRules())
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Moves) != 1 || filepath.Base(plan.Moves[0].From) != "keep.txt" {
		t.Fatalf("only keep.txt should be planned, got %+v", plan.Moves)
	}
}

func TestBuildPlanDeterministicOrder(t *testing.T) {
	dir := seedDir(t, "z.txt", "a.txt", "m.txt")

	plan, err := BuildPlan(dir, DefaultRules())
	if err != nil {
		t.Fatal(err)
	}
	froms := make([]string, len(plan.Moves))
	for i, m := range plan.Moves {
		froms[i] = m.From
	}
	if !sort.StringsAreSorted(froms) {
		t.Fatalf("moves must be sorted by From, got %v", froms)
	}
}

func TestBuildPlanCollisionSuffixes(t *testing.T) {
	dir := seedDir(t, "a.txt")
	// a.txt already organized in destination
	if err := os.MkdirAll(filepath.Join(dir, "documents"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "documents", "a.txt"), []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}

	plan, err := BuildPlan(dir, DefaultRules())
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Moves) != 1 {
		t.Fatalf("want 1 move, got %+v", plan.Moves)
	}
	wantTo := filepath.Join(dir, "documents", "a-1.txt")
	if plan.Moves[0].To != wantTo {
		t.Fatalf("collision suffix: got %q, want %q", plan.Moves[0].To, wantTo)
	}
}

func TestBuildPlanNotADirectory(t *testing.T) {
	dir := seedDir(t, "f.txt")

	_, err := BuildPlan(filepath.Join(dir, "f.txt"), DefaultRules())
	if err == nil || !errors.Is(err, ErrNotDirectory) {
		t.Fatalf("want error wrapping ErrNotDirectory, got %v", err)
	}

	_, err = BuildPlan(filepath.Join(dir, "missing"), DefaultRules())
	if err == nil || !errors.Is(err, ErrNotDirectory) {
		t.Fatalf("missing dir: want ErrNotDirectory, got %v", err)
	}
}

// --- Apply ---------------------------------------------------------------

func TestApplyMovesFiles(t *testing.T) {
	dir := seedDir(t, "a.jpg", "b.pdf")
	plan, err := BuildPlan(dir, DefaultRules())
	if err != nil {
		t.Fatal(err)
	}

	report, err := Apply(plan, ApplyOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Moved) != 2 || len(report.Errors) != 0 {
		t.Fatalf("report: %+v", report)
	}
	if _, err := os.Stat(filepath.Join(dir, "images", "a.jpg")); err != nil {
		t.Fatalf("a.jpg not moved: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "a.jpg")); !os.IsNotExist(err) {
		t.Fatal("source a.jpg still present")
	}
}

func TestApplyDryRun(t *testing.T) {
	dir := seedDir(t, "a.jpg")
	plan, _ := BuildPlan(dir, DefaultRules())

	report, err := Apply(plan, ApplyOptions{DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Skipped) != 1 || len(report.Moved) != 0 {
		t.Fatalf("dry run report: %+v", report)
	}
	if _, err := os.Stat(filepath.Join(dir, "a.jpg")); err != nil {
		t.Fatal("dry run must not move files")
	}
	if _, err := os.Stat(filepath.Join(dir, "images")); !os.IsNotExist(err) {
		t.Fatal("dry run must not create category dirs")
	}
}

func TestApplyContinuesPastFailures(t *testing.T) {
	dir := seedDir(t, "a.jpg", "b.pdf")
	plan, _ := BuildPlan(dir, DefaultRules())

	// sabotage: remove one source after planning
	if err := os.Remove(filepath.Join(dir, "a.jpg")); err != nil {
		t.Fatal(err)
	}

	report, err := Apply(plan, ApplyOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Errors) != 1 {
		t.Fatalf("want 1 per-move error, got %+v", report.Errors)
	}
	if len(report.Moved) != 1 {
		t.Fatalf("the other move must still happen: %+v", report)
	}
}

// --- Manifest + Undo -----------------------------------------------------

func TestManifestRoundTripAndUndo(t *testing.T) {
	dir := seedDir(t, "a.jpg", "b.pdf")
	plan, _ := BuildPlan(dir, DefaultRules())
	report, err := Apply(plan, ApplyOptions{})
	if err != nil {
		t.Fatal(err)
	}

	manifest := filepath.Join(dir, "manifest.json")
	if err := WriteManifest(manifest, report.Moved); err != nil {
		t.Fatal(err)
	}

	loaded, err := LoadManifest(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded) != 2 {
		t.Fatalf("manifest round-trip: %+v", loaded)
	}

	undo, err := Undo(loaded)
	if err != nil {
		t.Fatal(err)
	}
	if len(undo.Moved) != 2 || len(undo.Errors) != 0 {
		t.Fatalf("undo report: %+v", undo)
	}
	if _, err := os.Stat(filepath.Join(dir, "a.jpg")); err != nil {
		t.Fatal("undo must restore a.jpg to the root")
	}
}

func TestLoadManifestErrors(t *testing.T) {
	if _, err := LoadManifest(filepath.Join(t.TempDir(), "missing.json")); err == nil {
		t.Fatal("missing manifest must error")
	}

	bad := filepath.Join(t.TempDir(), "bad.json")
	if err := os.WriteFile(bad, []byte("{nope"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadManifest(bad); err == nil {
		t.Fatal("invalid JSON must error")
	}
}

func TestUndoContinuesPastFailures(t *testing.T) {
	dir := seedDir(t, "a.jpg", "b.pdf")
	plan, _ := BuildPlan(dir, DefaultRules())
	report, _ := Apply(plan, ApplyOptions{})

	// sabotage one moved file
	if err := os.Remove(report.Moved[0].To); err != nil {
		t.Fatal(err)
	}

	undo, err := Undo(report.Moved)
	if err != nil {
		t.Fatal(err)
	}
	if len(undo.Errors) != 1 || len(undo.Moved) != 1 {
		t.Fatalf("undo must continue past failures: %+v", undo)
	}
}
