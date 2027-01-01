package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/hecatehq/cairnline/internal/app"
	"github.com/hecatehq/cairnline/internal/core"
	"github.com/hecatehq/cairnline/internal/sqlitestore"
)

var version = "0.0.0-dev"

func main() {
	dbPath := flag.String("db", "", "path to a SQLite database file; empty uses in-memory state")
	profile := flag.String("profile", "operator", "operator, observer, reviewer, or worker")
	project := flag.String("project", "", "project ID for restricted profiles")
	worker := flag.String("worker", "", "stable identity for a worker profile")
	showVersion := flag.Bool("version", false, "print the Cairnline version and exit")
	flag.Parse()
	if flag.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "cairnline: unexpected positional arguments (use flags only)")
		os.Exit(2)
	}

	if *showVersion {
		fmt.Fprintf(os.Stdout, "cairnline %s\n", version)
		return
	}

	ctx := context.Background()
	store := core.Store(core.NewMemoryStore())
	if *dbPath != "" {
		sqliteStore, err := sqlitestore.Open(ctx, *dbPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "cairnline: %v\n", err)
			os.Exit(1)
		}
		defer sqliteStore.Close()
		store = sqliteStore
	}
	service := core.NewService(store)
	server, err := app.NewScopedServer(service, version, *profile, *project, *worker)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if err := server.Serve(ctx, os.Stdin, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "cairnline: %v\n", err)
		os.Exit(1)
	}
}
