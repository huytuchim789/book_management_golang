package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"go-workshop/go_prj/internal/adapter/persistence/sqlite"
)

func main() {
	dbPath := flag.String("db", "bookhub.db", "SQLite database file")
	schemaDir := flag.String("dir", "db/schema", "directory of .sql schema files (sorted by name)")
	flag.Parse()

	db, err := sqlite.Open(*dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := sqlite.Migrate(db, *schemaDir); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("database ready: %s (schema from %s)\n", *dbPath, *schemaDir)
	os.Exit(0)
}
