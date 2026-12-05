package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/antine75/tjanitor/internal/janitor"
	"github.com/antine75/tjanitor/internal/probe"
)

const usageText = `usage: tjanitor [flags] <directory>

Removes stale directories under <directory> once they are older than --ttl.
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("tjanitor", flag.ContinueOnError)
	fs.SetOutput(stderr)
	ttl := fs.Duration("ttl", 24*time.Hour, "minimum age of a directory before removal")
	dryRun := fs.Bool("dry-run", false, "list candidates without deleting anything")
	healthURL := fs.String("health-url", "", "optional RPC endpoint probed before cleaning")
	asJSON := fs.Bool("json", false, "print the candidate list as JSON")
	fs.Usage = func() {
		fmt.Fprint(stderr, usageText)
		fs.PrintDefaults()
	}

	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		fs.Usage()
		return 2
	}
	if *ttl <= 0 {
		fmt.Fprintln(stderr, "tjanitor: --ttl must be greater than zero")
		return 2
	}

	root := fs.Arg(0)
	if *healthURL != "" {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := probe.Healthy(ctx, http.DefaultClient, *healthURL); err != nil {
			fmt.Fprintf(stderr, "tjanitor: health check failed: %v\n", err)
			return 3
		}
	}

	plan, err := janitor.Plan(janitor.Options{Root: root, TTL: *ttl, Now: time.Now()})
	if err != nil {
		fmt.Fprintf(stderr, "tjanitor: %v\n", err)
		return 1
	}

	if *asJSON {
		encoder := json.NewEncoder(stdout)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(plan); err != nil {
			fmt.Fprintf(stderr, "tjanitor: %v\n", err)
			return 1
		}
	} else {
		printPlan(stdout, plan)
	}

	if *dryRun {
		fmt.Fprintf(stdout, "dry run: %d directories would be removed\n", len(plan))
		return 0
	}

	removed, err := janitor.Apply(plan)
	if err != nil {
		fmt.Fprintf(stderr, "tjanitor: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "removed %d directories (%d bytes)\n", removed, janitor.TotalBytes(plan))
	return 0
}

func printPlan(w io.Writer, plan []janitor.Entry) {
	for _, entry := range plan {
		fmt.Fprintf(w, "%.1fh\t%d bytes\t%s\n", entry.AgeHours, entry.SizeBytes, entry.Path)
	}
}
