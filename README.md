# File Organizer

**ZeroCourse — Systems Languages, Course 2: Go Foundations**

A CLI that sorts a messy directory into category folders — with a plan/
apply split, an undo manifest, and rules behind an interface. Small
enough to finish, real enough to use on your own Downloads folder. If
you write Ruby, this is where Go's explicitness stops feeling like
bureaucracy and starts feeling like a contract.

## What you build

Everything in `organizer/` marked `GRADED`:

| Piece | The lesson |
|-------|-----------|
| `ExtensionRule`, `PrefixRule` | Interfaces the Go way — small, satisfied implicitly |
| `Categorize` | First-match-wins over a rule chain; wrapped sentinel errors (`errors.Is`) |
| `BuildPlan` | Deterministic scans, collision suffixes, plan-before-do |
| `Apply` | Dry-run vs real; per-item failures collected, batch continues |
| `WriteManifest` / `LoadManifest` / `Undo` | JSON round-trip and reversal — your undo log |

The CLI in `cmd/organizer/` is working scaffolding: it comes alive as
you implement the library.

## Getting started

```bash
go test ./organizer/...        # 26 failures to turn green
go run ./cmd/organizer -dir /tmp/mess -dry-run
```

Note on the skeleton: stubs return zero values rather than panicking —
in Go a panic aborts the whole test binary and would hide every other
result. A few negative-case subtests therefore pass vacuously at first;
they stay honest as you implement.

## Tips

- `errors.Is` only works if you WRAP: `fmt.Errorf("context: %w", ErrEmptyName)`.
- `BuildPlan` computes collision suffixes against both the destination
  directory on disk AND moves already planned this run.
- `Apply` and `Undo` share a shape — resist the urge to abstract them
  until both work (this repo is small enough to see the Rule of Three).
- Table-driven tests with `t.Run` are the house style here; read the
  test file before you write a line.

## How this is graded

CI runs `go vet` and the suite on every push; the artifact feeds the
review pipeline. Your mentor looks for idiomatic error wrapping, no
naked returns of half-built plans, and the standard library doing all
the work — this repo needs zero dependencies.
