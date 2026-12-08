// Command build-snapshot validates the catalog data files in this repository
// and builds the static catalog published to GitHub Pages. See
// docs/DEPLOYMENT.md.
//
//	build-snapshot -check                 # validate only (CI on pull requests)
//	build-snapshot -out ../catalog        # validate, then write the catalog branch
package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/Cawlumm/open-exercise-db/internal/snapshot"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("build-snapshot", flag.ContinueOnError)
	fs.SetOutput(stderr)
	data := fs.String("data", "..", "repository root holding exercises/, images/ and taxonomy.json")
	out := fs.String("out", "", "directory to write into (the checked-out catalog branch root)")
	check := fs.Bool("check", false, "validate the data files and exit without writing")
	imageBase := fs.String("image-base", snapshot.DefaultImageBase, "prefix of published image URLs (a mirror can pass its own host, or a relative path)")
	source := fs.String("source", snapshot.DefaultSource, "source recorded in the manifest")
	confirm := fs.Bool("confirm-removals", false, "publish even if en shrank to under half the published count or a published locale is gone")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *out == "" && !*check {
		fmt.Fprintln(stderr, "build-snapshot: -out or -check is required")
		return 2
	}

	d, err := snapshot.Load(*data)
	if err != nil {
		fmt.Fprintln(stderr, "build-snapshot: invalid data:", err)
		return 1
	}
	if *check {
		cols, err := snapshot.Render(d, *imageBase)
		if err != nil {
			fmt.Fprintln(stderr, "build-snapshot:", err)
			return 1
		}
		fmt.Fprintf(stdout, "ok: %d exercises, %d images, %d locales\n", len(d.Exercises), len(d.Images), len(cols))
		return 0
	}

	cfg := &snapshot.Config{Data: d, Out: *out, Source: *source, ImageBase: *imageBase, ConfirmRemovals: *confirm, Log: stderr}
	res, err := snapshot.Build(cfg)
	if err != nil {
		fmt.Fprintln(stderr, "build-snapshot: refusing to publish:", err)
		return 1
	}
	for _, l := range res.Locales {
		fmt.Fprintf(stderr, "  %s: %d exercises, %s\n", l.Code, l.Total, l.File)
	}
	fmt.Fprintf(stderr, "  %d new images\n", res.NewImages)
	if res.Changed {
		fmt.Fprintln(stdout, "changed", res.GeneratedAt)
	} else {
		fmt.Fprintln(stdout, "unchanged")
	}
	return 0
}
