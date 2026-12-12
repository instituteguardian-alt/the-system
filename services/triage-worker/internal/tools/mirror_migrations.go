//go:build ignore

// mirror_migrations mirrors the canonical embedded migrations (this package's
// migrations/ dir) to infra/migrations at the repo root.
//
// Run from services/triage-worker:
//
//	go generate ./internal/db/
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func main() {
	check := flag.Bool("check", false, "verify mirror is in sync; exit 1 on drift")
	flag.Parse()

	if _, err := os.Stat("migrations"); err != nil {
		fatalf("expected CWD to contain migrations/ (run via: go generate ./internal/db/): %v", err)
	}

	srcDir := "migrations"
	dstDir := filepath.Join("..", "..", "..", "..", "infra", "migrations")

	srcFiles, err := listSQL(srcDir)
	if err != nil {
		fatalf("list source %s: %v", srcDir, err)
	}
	if len(srcFiles) == 0 {
		fatalf("no migrations found in %s", srcDir)
	}

	if err := os.MkdirAll(dstDir, 0o755); err != nil {
		fatalf("mkdir %s: %v", dstDir, err)
	}

	dstFiles, err := listSQL(dstDir)
	if err != nil {
		fatalf("list dest %s: %v", dstDir, err)
	}

	srcSet := toSet(srcFiles)
	var drift []string

	for _, name := range srcFiles {
		src := filepath.Join(srcDir, name)
		dst := filepath.Join(dstDir, name)
		srcBytes, err := os.ReadFile(src)
		if err != nil {
			fatalf("read %s: %v", src, err)
		}
		dstBytes, rerr := os.ReadFile(dst)
		if rerr == nil && string(dstBytes) == string(srcBytes) {
			continue
		}
		if rerr != nil && !os.IsNotExist(rerr) {
			fatalf("read %s: %v", dst, rerr)
		}
		if *check {
			drift = append(drift, name)
			continue
		}
		if err := os.WriteFile(dst, srcBytes, 0o644); err != nil {
			fatalf("write %s: %v", dst, err)
		}
		fmt.Printf("mirror: wrote %s\n", dst)
	}

	// Destination-only files (e.g. infra/migrations/014+) are owned by infra
	// and must NOT be deleted. Report them in check mode as "extra" only.
	for _, name := range dstFiles {
		if _, ok := srcSet[name]; ok {
			continue
		}
		if *check {
			drift = append(drift, name+" (extra in infra; not deleted)")
			continue
		}
		fmt.Printf("mirror: leaving infra-only migration %s intact\n", name)
	}

	if *check {
		if len(drift) > 0 {
			sort.Strings(drift)
			fmt.Fprintln(os.Stderr, "::error::infra/migrations is out of sync with internal/db/migrations:")
			for _, d := range drift {
				fmt.Fprintf(os.Stderr, "  - %s\n", d)
			}
			fmt.Fprintln(os.Stderr, "Run: cd services/triage-worker && go generate ./internal/db/")
			os.Exit(1)
		}
		fmt.Println("mirror: in sync")
		return
	}
	fmt.Printf("mirror: %d files, in sync\n", len(srcFiles))
}

func listSQL(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".sql") {
			continue
		}
		out = append(out, e.Name())
	}
	sort.Strings(out)
	return out, nil
}

func toSet(xs []string) map[string]struct{} {
	m := make(map[string]struct{}, len(xs))
	for _, x := range xs {
		m[x] = struct{}{}
	}
	return m
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "::error::"+format+"\n", args...)
	os.Exit(1)
}
