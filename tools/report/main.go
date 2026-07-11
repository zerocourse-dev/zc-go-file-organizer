// Command report converts `go test -json` output (go-test.json) into
// the RSpec-compatible test-results.json the ZeroCourse grading
// pipeline stores. You never need to touch this file.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"
)

type event struct {
	Action  string
	Package string
	Test    string
	Elapsed float64
	Output  string
}

type example struct {
	Description     string  `json:"description"`
	FullDescription string  `json:"full_description"`
	Status          string  `json:"status"`
	FilePath        string  `json:"file_path"`
	LineNumber      *int    `json:"line_number"`
	RunTime         float64 `json:"run_time"`
	Exception       *string `json:"exception"`
}

func main() {
	in, err := os.Open("go-test.json")
	if err != nil {
		fmt.Fprintln(os.Stderr, "report: ", err)
		os.Exit(1)
	}
	defer in.Close()

	status := map[string]string{}
	elapsed := map[string]float64{}
	output := map[string][]string{}
	pkg := map[string]string{}

	sc := bufio.NewScanner(in)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	for sc.Scan() {
		var e event
		if json.Unmarshal(sc.Bytes(), &e) != nil || e.Test == "" {
			continue
		}
		key := e.Package + "/" + e.Test
		pkg[key] = e.Package
		switch e.Action {
		case "pass":
			status[key] = "passed"
			elapsed[key] = e.Elapsed
		case "fail":
			status[key] = "failed"
			elapsed[key] = e.Elapsed
		case "skip":
			status[key] = "pending"
		case "output":
			line := strings.TrimRight(e.Output, "\n")
			if t := strings.TrimSpace(line); t != "" && !strings.HasPrefix(t, "=== RUN") &&
				!strings.HasPrefix(t, "--- PASS") && !strings.HasPrefix(t, "=== PAUSE") &&
				!strings.HasPrefix(t, "=== CONT") {
				output[key] = append(output[key], line)
			}
		}
	}

	keys := make([]string, 0, len(status))
	for k := range status {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var examples []example
	failures := 0
	pending := 0
	var duration float64
	for _, k := range keys {
		st := status[k]
		name := strings.TrimPrefix(k, pkg[k]+"/")
		ex := example{
			Description:     name,
			FullDescription: pkg[k] + " " + name,
			Status:          st,
			FilePath:        pkg[k],
			RunTime:         elapsed[k],
		}
		duration += elapsed[k]
		switch st {
		case "failed":
			failures++
			msg := strings.Join(output[k], "\n")
			if msg == "" {
				msg = "test failed (no output captured)"
			}
			if len(msg) > 4000 {
				msg = msg[:4000]
			}
			ex.Exception = &msg
		case "pending":
			pending++
		}
		examples = append(examples, ex)
	}

	result := map[string]any{
		"version":  "ZeroCourse go test JSON Converter",
		"examples": examples,
		"summary": map[string]any{
			"duration":      duration,
			"example_count": len(examples),
			"failure_count": failures,
			"pending_count": pending,
		},
		"summary_line": fmt.Sprintf("%d examples, %d failures", len(examples), failures),
		"generated_at": time.Now().UTC().Format(time.RFC3339),
	}

	out, err := os.Create("test-results.json")
	if err != nil {
		fmt.Fprintln(os.Stderr, "report: ", err)
		os.Exit(1)
	}
	defer out.Close()
	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	if err := enc.Encode(result); err != nil {
		fmt.Fprintln(os.Stderr, "report: ", err)
		os.Exit(1)
	}
	fmt.Printf("test-results.json: %d examples, %d failures\n", len(examples), failures)
}
