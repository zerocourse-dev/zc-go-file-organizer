package organizer

// BuildPlan scans dir (non-recursively) and produces the Plan that
// would sort every regular file into its category subdirectory
// (dir/<category>/<name>).
//
// Rules of the scan, all pinned by tests:
//
//   - directories and hidden files (name starting with ".") are skipped
//   - files already inside a category directory are not touched (the
//     scan is non-recursive, so this falls out naturally)
//   - moves are sorted by From so plans are deterministic
//   - name collisions inside a category get "-1", "-2", ... suffixes
//     BEFORE the extension: "a.txt", "a-1.txt", "a-2.txt" (collisions
//     with files already in the destination directory count too)
//   - a dir that does not exist or is a file returns an error wrapping
//     ErrNotDirectory
//
// GRADED.
func BuildPlan(dir string, rules []Rule) (Plan, error) {
	_ = dir
	_ = rules
	return Plan{}, nil // TODO(you): implement
}

// ApplyOptions controls Apply.
type ApplyOptions struct {
	// DryRun previews: nothing on disk changes, every move lands in
	// Report.Skipped.
	DryRun bool
}

// Apply executes a plan: creates category directories as needed and
// renames files. A failed move (e.g. source vanished) is recorded in
// Report.Errors and Apply CONTINUES with the remaining moves — one
// bad file must not abort the batch.
//
// GRADED.
func Apply(plan Plan, opts ApplyOptions) (Report, error) {
	_ = plan
	_ = opts
	return Report{}, nil // TODO(you): implement
}
