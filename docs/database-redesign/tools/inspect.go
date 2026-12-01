//go:build ignore

// Run with go run docs/database-redesign/tools/inspect.go. No daemon is started.
package main

import (
	"database/sql"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/mirza/telesync/internal/channelstore"
)

func main() {
	copyPath := flag.String("copy", "", "inspect a consistent SQLite backup read-only; never migrate it")
	freshDir := flag.String("fresh", "", "create a new directory for a disposable migrated fixture")
	flag.Parse()
	if (*copyPath == "") == (*freshDir == "") {
		log.Fatal("choose exactly one of -copy or -fresh")
	}
	path, err := filepath.Abs(*copyPath)
	check(err)
	if *freshDir != "" {
		check(os.Mkdir(*freshDir, 0700)) // Require exclusive creation; Open runs migrations.
		path, err = filepath.Abs(filepath.Join(*freshDir, "catalog.db"))
		check(err)
		store, err := channelstore.Open(path, channelstore.Options{})
		check(err)
		check(store.Close())
	}
	u := url.URL{Scheme: "file", Path: path}
	db, err := sql.Open("sqlite", u.String()+"?mode=ro&_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)")
	check(err)
	defer db.Close()
	tx, err := db.Begin()
	check(err)
	defer tx.Rollback()
	report := map[string]any{}
	for name, query := range map[string]string{
		"version": "SELECT sqlite_version() AS version", "migrations": "SELECT version FROM schema_version ORDER BY version",
		"journal_mode": "PRAGMA journal_mode", "foreign_keys": "PRAGMA foreign_keys", "busy_timeout": "PRAGMA busy_timeout",
		"foreign_key_check": "PRAGMA foreign_key_check",
	} {
		report[name] = collect(tx, query)
	}
	catalog := collect(tx, `SELECT type, name, tbl_name, sql FROM sqlite_schema ORDER BY type, name`)
	report["catalog"] = catalog
	tables := map[string]any{}
	indexes := map[string]any{}
	for _, obj := range catalog {
		name := obj["name"].(string)
		if obj["type"] != "table" {
			continue
		}
		info := map[string]any{}
		for _, pragma := range []string{"table_info", "table_xinfo", "index_list", "foreign_key_list"} {
			rows := collect(tx, fmt.Sprintf("PRAGMA %s(%s)", pragma, quote(name)))
			info[pragma] = rows
			if pragma == "index_list" {
				for _, idx := range rows {
					idxName := idx["name"].(string)
					indexes[idxName] = collect(tx, "PRAGMA index_xinfo("+quote(idxName)+")")
				}
			}
		}
		tables[name] = info
	}
	report["tables"], report["indexes"] = tables, indexes
	check(tx.Commit())
	check(json.NewEncoder(os.Stdout).Encode(report))
}

func quote(name string) string { return "'" + strings.ReplaceAll(name, "'", "''") + "'" }

func collect(tx *sql.Tx, query string) []map[string]any {
	rows, err := tx.Query(query)
	check(err)
	defer rows.Close()
	names, err := rows.Columns()
	check(err)
	out := []map[string]any{}
	for rows.Next() {
		values := make([]any, len(names))
		dest := make([]any, len(names))
		for i := range values {
			dest[i] = &values[i]
		}
		check(rows.Scan(dest...))
		row := map[string]any{}
		for i, name := range names {
			row[name] = values[i]
		}
		out = append(out, row)
	}
	check(rows.Err())
	return out
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
