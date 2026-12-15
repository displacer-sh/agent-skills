// Command skillgen writes each coding agent's files from the skills in
// skills/. With -check it writes nothing and fails if they are out of date.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"displacer.sh/agent-skills/internal/gen"
	"displacer.sh/agent-skills/internal/skill"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	fs := flag.NewFlagSet("skillgen", flag.ContinueOnError)
	check := fs.Bool("check", false, "fail if the generated files are out of date, writing nothing")
	root := fs.String("root", ".", "the repository's root")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	c, err := gen.LoadCatalog(filepath.Join(*root, "catalog.yaml"))
	if err != nil {
		return fail(err)
	}
	skills, err := skill.LoadAll(filepath.Join(*root, "skills"))
	if err != nil {
		return fail(err)
	}
	t, err := gen.Build(c, skills)
	if err != nil {
		return fail(err)
	}
	if *check {
		diff, err := t.Diff(*root)
		if err != nil {
			return fail(err)
		}
		if len(diff) > 0 {
			for _, d := range diff {
				fmt.Fprintln(os.Stderr, d)
			}
			fmt.Fprintln(os.Stderr, "generated files are out of date: run make build and commit the result")
			return 1
		}
		fmt.Printf("%d skills, %d generated files, up to date\n", len(skills), len(t.Files))
		return 0
	}
	if err := t.Write(*root); err != nil {
		return fail(err)
	}
	fmt.Printf("%d skills, %d generated files written\n", len(skills), len(t.Files))
	return 0
}

func fail(err error) int {
	fmt.Fprintln(os.Stderr, "skillgen:", err)
	return 1
}
