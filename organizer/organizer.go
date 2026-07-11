// Package organizer sorts a messy directory into category subdirectories.
//
// The lessons live in the seams: structs that model the plan/apply split,
// a Rule interface with multiple implementations, wrapped sentinel errors
// the tests inspect with errors.Is, and nothing beyond the standard
// library.
package organizer

import (
	"errors"
)

// Sentinel errors. The tests check for these with errors.Is — your
// implementations must wrap them (fmt.Errorf("...: %w", ErrX)), not
// return bare new errors.
var (
	// ErrEmptyName is returned when a file name is empty.
	ErrEmptyName = errors.New("empty file name")
	// ErrNotDirectory is returned when the scan target is not a directory.
	ErrNotDirectory = errors.New("not a directory")
)

// Move is one planned file move.
type Move struct {
	From string `json:"from"` // absolute source path
	To   string `json:"to"`   // absolute destination path
}

// Plan is the full set of moves for one directory, in deterministic
// (sorted-by-From) order.
type Plan struct {
	Dir   string `json:"dir"`
	Moves []Move `json:"moves"`
}

// Report says what Apply actually did.
type Report struct {
	Moved   []Move   // moves that succeeded
	Skipped []Move   // moves skipped (dry run)
	Errors  []error  // per-move failures (Apply continues past them)
}

// Rule decides whether a file belongs to a category. First matching
// rule wins; see BuildPlan.
type Rule interface {
	// Match reports whether this rule claims the file name.
	Match(name string) bool
	// Category is the destination subdirectory for matched files.
	Category() string
}

// ExtensionRule matches by file extension (case-insensitive, with or
// without the leading dot).
//
// GRADED. NewExtensionRule("images", "jpg", ".PNG") must match
// "photo.JPG" and "art.png".
type ExtensionRule struct {
	category string
	exts     map[string]bool
}

// NewExtensionRule builds an ExtensionRule. GRADED.
func NewExtensionRule(category string, exts ...string) *ExtensionRule {
	// TODO(you): implement. Stubs return zero values instead of
	// panicking — a panic would abort the whole test binary and hide
	// every other test's result.
	_ = category
	_ = exts
	return &ExtensionRule{}
}

// Match implements Rule. GRADED.
func (r *ExtensionRule) Match(name string) bool {
	_ = name
	return false // TODO(you): implement
}

// Category implements Rule. GRADED.
func (r *ExtensionRule) Category() string {
	return "" // TODO(you): implement
}

// PrefixRule matches file names by prefix (case-sensitive) — think
// "invoice-2026-01.pdf" → "invoices" regardless of extension.
//
// GRADED.
type PrefixRule struct {
	category string
	prefix   string
}

// NewPrefixRule builds a PrefixRule. GRADED.
func NewPrefixRule(category, prefix string) *PrefixRule {
	_ = category
	_ = prefix
	return &PrefixRule{} // TODO(you): implement
}

// Match implements Rule. GRADED.
func (r *PrefixRule) Match(name string) bool {
	_ = name
	return false // TODO(you): implement
}

// Category implements Rule. GRADED.
func (r *PrefixRule) Category() string {
	return "" // TODO(you): implement
}

// DefaultRules is the rule chain the CLI uses. Order matters: earlier
// rules win. Provided so your Categorize and the tests agree on the
// world's shape.
func DefaultRules() []Rule {
	return []Rule{
		NewPrefixRule("invoices", "invoice-"),
		NewExtensionRule("images", "jpg", "jpeg", "png", "gif", "svg", "webp"),
		NewExtensionRule("documents", "pdf", "doc", "docx", "txt", "md"),
		NewExtensionRule("audio", "mp3", "wav", "flac"),
		NewExtensionRule("video", "mp4", "mov", "mkv"),
		NewExtensionRule("archives", "zip", "tar", "gz", "7z"),
		NewExtensionRule("code", "go", "rs", "zig", "rb", "js", "ts", "py"),
	}
}

// Categorize returns the category for a file name using the given
// rules (first match wins), or "other" when nothing matches.
// An empty name returns an error wrapping ErrEmptyName.
//
// GRADED.
func Categorize(name string, rules []Rule) (string, error) {
	_ = name
	_ = rules
	return "", nil // TODO(you): implement
}
