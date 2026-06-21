package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: go run ./cmd/newmigration <name>")
		os.Exit(1)
	}
	name := os.Args[1]
	dir := "migrations"

	if err := os.MkdirAll(dir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	next := nextSeq(dir)
	for _, suffix := range []string{"up", "down"} {
		fn := filepath.Join(dir, fmt.Sprintf("%04d_%s.%s.sql", next, name, suffix))
		if err := os.WriteFile(fn, nil, 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("created", fn)
	}

}

var seqRE = regexp.MustCompile(`^(\d+)_`)

func nextSeq(dir string) int {
	entries, _ := os.ReadDir(dir)
	max := 0
	for _, e := range entries {
		m := seqRE.FindStringSubmatch(e.Name())
		if m == nil {
			continue
		}
		n, _ := strconv.Atoi(m[1])
		if n > max {
			max = n
		}
	}
	return max + 1
}
