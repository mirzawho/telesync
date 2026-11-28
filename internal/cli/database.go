package cli

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/mirza/telesync/internal/channelstore"
	"github.com/mirza/telesync/internal/daemonlock"
)

const databaseUsage = `usage:
  telesync database backup <destination> [--config <path>]
  telesync database restore <backup> --yes [--config <path>]
  telesync database delete --yes [--config <path>]
`

func (a *App) runDatabase(ctx context.Context, args []string) int {
	if len(args) == 0 {
		fmt.Fprint(a.deps.Stderr, databaseUsage)
		return 2
	}
	operation := args[0]
	args = args[1:]

	var (
		configPath string
		confirmed  bool
		configSeen bool
		yesSeen    bool
		positions  []string
	)
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--config":
			if configSeen {
				fmt.Fprint(a.deps.Stderr, "database: --config may only be specified once\n")
				fmt.Fprint(a.deps.Stderr, databaseUsage)
				return 2
			}
			configSeen = true
			if i+1 >= len(args) || strings.TrimSpace(args[i+1]) == "" {
				fmt.Fprint(a.deps.Stderr, "database: --config needs a file path\n")
				fmt.Fprint(a.deps.Stderr, databaseUsage)
				return 2
			}
			configPath = strings.TrimSpace(args[i+1])
			i++
		case "--yes":
			if yesSeen {
				fmt.Fprint(a.deps.Stderr, "database: --yes may only be specified once\n")
				fmt.Fprint(a.deps.Stderr, databaseUsage)
				return 2
			}
			yesSeen = true
			confirmed = true
		default:
			if strings.HasPrefix(args[i], "-") {
				fmt.Fprintf(a.deps.Stderr, "database: unknown flag %q\n", args[i])
				fmt.Fprint(a.deps.Stderr, databaseUsage)
				return 2
			}
			positions = append(positions, args[i])
		}
	}

	switch operation {
	case "backup":
		if len(positions) != 1 || confirmed || strings.TrimSpace(positions[0]) == "" {
			fmt.Fprint(a.deps.Stderr, databaseUsage)
			return 2
		}
	case "restore":
		if len(positions) != 1 || strings.TrimSpace(positions[0]) == "" {
			fmt.Fprint(a.deps.Stderr, databaseUsage)
			return 2
		}
		if !confirmed {
			fmt.Fprint(a.deps.Stderr, "database restore requires --yes\n")
			fmt.Fprint(a.deps.Stderr, databaseUsage)
			return 2
		}
	case "delete":
		if len(positions) != 0 {
			fmt.Fprint(a.deps.Stderr, databaseUsage)
			return 2
		}
		if !confirmed {
			fmt.Fprint(a.deps.Stderr, "database delete requires --yes\n")
			fmt.Fprint(a.deps.Stderr, databaseUsage)
			return 2
		}
	default:
		fmt.Fprintf(a.deps.Stderr, "database: unknown operation %q\n", operation)
		fmt.Fprint(a.deps.Stderr, databaseUsage)
		return 2
	}

	cfg, path, created, err := a.loadConfigPath(configPath)
	if created {
		a.announceCreated(path)
	}
	if err != nil {
		fmt.Fprintf(a.deps.Stderr, "database: %v\n", err)
		return 1
	}

	lockPath := filepath.Join(cfg.Runtime.DataDir, "daemon.lock")
	lock, err := daemonlock.Acquire(lockPath)
	if err != nil {
		if errors.Is(err, daemonlock.ErrAlreadyHeld) {
			fmt.Fprint(a.deps.Stderr, "database: persistence is locked by a running daemon\n")
		} else {
			fmt.Fprintf(a.deps.Stderr, "database: acquire persistence lock: %v\n", err)
		}
		return 1
	}
	defer lock.Close()

	databasePath := filepath.Join(cfg.Runtime.DataDir, "channels.db")
	switch operation {
	case "backup":
		if err := channelstore.BackupDatabase(ctx, databasePath, positions[0]); err != nil {
			fmt.Fprintf(a.deps.Stderr, "database backup: %v\n", err)
			return 1
		}
		fmt.Fprintf(a.deps.Stdout, "database backup created at %s\n", positions[0])
	case "restore":
		if err := channelstore.RestoreDatabase(ctx, databasePath, positions[0]); err != nil {
			fmt.Fprintf(a.deps.Stderr, "database restore: %v\n", err)
			return 1
		}
		fmt.Fprintf(a.deps.Stdout, "database restored from %s\n", positions[0])
	case "delete":
		store, err := channelstore.Open(databasePath, channelstore.Options{})
		if err != nil {
			fmt.Fprintf(a.deps.Stderr, "database delete: open database: %v\n", err)
			return 1
		}
		clearErr := store.Clear(ctx)
		closeErr := store.Close()
		if clearErr != nil {
			fmt.Fprintf(a.deps.Stderr, "database delete: %v\n", clearErr)
			return 1
		}
		if closeErr != nil {
			fmt.Fprintf(a.deps.Stderr, "database delete: close database: %v\n", closeErr)
			return 1
		}
		fmt.Fprint(a.deps.Stdout,
			"database records cleared; the database file and schema were preserved, and external session/cache files were left untouched\n")
	}
	return 0
}
