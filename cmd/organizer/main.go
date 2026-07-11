// Command organizer sorts a directory into category subdirectories.
//
// Working scaffolding: this CLI is wired and ready — it starts doing
// something real the moment your organizer package functions stop
// panicking. You may extend it, but the graded surface is the library.
//
//	organizer -dir ~/Downloads -dry-run
//	organizer -dir ~/Downloads -manifest moves.json
//	organizer -undo moves.json
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/zerocourse-dev/zc-go-file-organizer/organizer"
)

func main() {
	dir := flag.String("dir", ".", "directory to organize")
	dryRun := flag.Bool("dry-run", false, "preview without moving anything")
	manifest := flag.String("manifest", "", "write an undo manifest to this path")
	undo := flag.String("undo", "", "undo the moves in this manifest and exit")
	flag.Parse()

	if *undo != "" {
		moves, err := organizer.LoadManifest(*undo)
		exitOn(err)
		report, err := organizer.Undo(moves)
		exitOn(err)
		fmt.Printf("undone: %d, errors: %d\n", len(report.Moved), len(report.Errors))
		return
	}

	plan, err := organizer.BuildPlan(*dir, organizer.DefaultRules())
	exitOn(err)

	report, err := organizer.Apply(plan, organizer.ApplyOptions{DryRun: *dryRun})
	exitOn(err)

	for _, m := range append(report.Moved, report.Skipped...) {
		fmt.Printf("%s -> %s\n", m.From, m.To)
	}
	for _, e := range report.Errors {
		fmt.Fprintf(os.Stderr, "error: %v\n", e)
	}

	if *manifest != "" && !*dryRun {
		exitOn(organizer.WriteManifest(*manifest, report.Moved))
		fmt.Printf("manifest written to %s\n", *manifest)
	}
}

func exitOn(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
