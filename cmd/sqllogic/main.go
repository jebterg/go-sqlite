package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/botao/go-sqlite/internal/sqllogic"
	"github.com/botao/go-sqlite/sqlite"
)

func main() {
	var (
		dsn        = flag.String("dsn", ":memory:", "SQLite DSN (ignored; runner uses per-file :memory:)")
		timeout    = flag.Duration("timeout", 30*time.Second, "per-statement/query timeout")
		root       = flag.String("root", "", "directory containing sqllogictest files")
		globs      = flag.String("globs", "*.test", "comma-separated globs under root")
		allowSkips = flag.Bool("allow-skips", true, "skip known-incompatible sqllogictest cases")
	)
	flag.Parse()

	if *root == "" {
		fmt.Fprintln(os.Stderr, "-root is required")
		os.Exit(2)
	}

	db, err := sqlite.Open(*dsn)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer db.Close()

	patterns := strings.Split(*globs, ",")
	var files []string
	for _, p := range patterns {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		matches, err := filepath.Glob(filepath.Join(*root, p))
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		files = append(files, matches...)
	}
	if len(files) == 0 {
		fmt.Fprintln(os.Stderr, "no test files matched")
		os.Exit(2)
	}

	r := &sqllogic.Runner{DB: db, Timeout: *timeout, AllowSkips: *allowSkips}
	ctx := context.Background()
	res, err := r.RunFiles(ctx, files)
	if err != nil {
		fmt.Fprintf(os.Stderr, "FAIL: %v\n", err)
		fmt.Fprintf(os.Stderr, "Ran statements=%d queries=%d skipped=%d\n", res.Statements, res.Queries, res.Skipped)
		os.Exit(1)
	}
	fmt.Printf("OK: statements=%d queries=%d skipped=%d\n", res.Statements, res.Queries, res.Skipped)
}
