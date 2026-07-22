// Command server runs the User Counter backend: a JSON API over SQLite plus the
// static frontend (counter app + feature-flag dashboard).
package main

import (
	"database/sql"
	"flag"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"usercounter/internal/api"
	appdb "usercounter/internal/db"
	"usercounter/internal/flags"
)

func main() {
	addr := flag.String("addr", ":8080", "HTTP listen address")
	dbPath := flag.String("db", "data/counters.db", "path to the SQLite database file")
	webDir := flag.String("web", "web", "directory of static frontend files")
	flag.Parse()

	if err := os.MkdirAll(filepath.Dir(*dbPath), 0o755); err != nil {
		log.Fatalf("create db dir: %v", err)
	}

	database, err := appdb.Open(*dbPath)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer database.Close()

	if err := appdb.Migrate(database); err != nil {
		log.Fatalf("migrate: %v", err)
	}
	if err := appdb.Seed(database); err != nil {
		log.Fatalf("seed: %v", err)
	}

	printDemoUsers(database)

	srv := api.NewServer(database, *webDir)
	log.Printf("User Counter running:")
	log.Printf("  Counter app  ->  http://localhost%s/", *addr)
	log.Printf("  Dashboard    ->  http://localhost%s/dashboard.html", *addr)
	log.Printf("  API base     ->  http://localhost%s/api", *addr)
	log.Printf("  Database     ->  %s", *dbPath)
	if err := http.ListenAndServe(*addr, srv); err != nil {
		log.Fatal(err)
	}
}

// printDemoUsers logs each seeded user's fixed bucket and current variant.
// Handy for the presenter: you can see exactly who is on "new" vs "old" and
// predict who will flip as you ramp the rollout percentage up.
func printDemoUsers(database *sql.DB) {
	store := flags.NewStore(database)
	f, err := store.Get(appdb.DefaultFlagKey)
	if err != nil {
		return
	}
	log.Printf("Feature flag %q: enabled=%v rollout=%d%%", f.Key, f.Enabled, f.RolloutPercentage)
	log.Printf("  %-8s %-7s %s", "user", "bucket", "variant")
	for _, u := range appdb.DemoUsers {
		e := flags.Evaluate(f, u)
		log.Printf("  %-8s %-7d %s", u, e.Bucket, e.Variant)
	}
}
