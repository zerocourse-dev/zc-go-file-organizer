package organizer

// The manifest is the undo log: the exact moves a run performed,
// serialized as JSON, so a later invocation can put everything back.

// WriteManifest serializes the moved entries of a Report to path as
// pretty-printed JSON (encoding/json). GRADED.
func WriteManifest(path string, moved []Move) error {
	_ = path
	_ = moved
	return nil // TODO(you): implement
}

// LoadManifest reads a manifest written by WriteManifest. A missing
// file or invalid JSON returns a wrapped error (the tests only require
// non-nil). GRADED.
func LoadManifest(path string) ([]Move, error) {
	_ = path
	return nil, nil // TODO(you): implement
}

// Undo reverses the given moves (renaming To back to From), in REVERSE
// order, continuing past individual failures exactly like Apply.
// GRADED.
func Undo(moves []Move) (Report, error) {
	_ = moves
	return Report{}, nil // TODO(you): implement
}
