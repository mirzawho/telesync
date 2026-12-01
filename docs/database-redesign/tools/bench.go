//go:build ignore

// Synthetic SQLite benchmark. Run from the repository root. All writes are
// confined to a new private temporary directory.
package main

import (
	"context"
	"database/sql"
	"encoding/csv"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"log"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/mirza/telesync/internal/channelstore"
)

const toolsDir = "docs/database-redesign/tools"

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func contents(path string) string {
	b, err := os.ReadFile(path)
	must(err)
	return string(b)
}

func openDB(path string, pool int) *sql.DB {
	u := url.URL{Scheme: "file", Path: path}
	db, err := sql.Open("sqlite", u.String()+"?_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)")
	must(err)
	db.SetMaxOpenConns(pool)
	return db
}

func main() {
	staticPlans := flag.Bool("static-plans", false, "emit planner evidence for statically resolvable inventory statements instead of timing")
	flag.Parse()
	dir, err := os.MkdirTemp("", "telesync-db-bench-")
	must(err)
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "fixture.db")
	store, err := channelstore.Open(path, channelstore.Options{})
	must(err)
	must(store.Close())
	db := openDB(path, 1)
	tx, err := db.Begin()
	must(err)
	_, err = tx.Exec(contents(filepath.Join(toolsDir, "seed.sql")))
	must(err)
	must(tx.Commit())
	_, err = db.Exec("ANALYZE")
	must(err)
	var fk int
	must(db.QueryRow(`SELECT count(*) FROM pragma_foreign_key_check`).Scan(&fk))
	if fk != 0 {
		log.Fatalf("%d foreign-key violations", fk)
	}
	if *staticPlans {
		inventoryPlans(db)
		must(db.Close())
		return
	}
	fmt.Println("# Synthetic baseline\n\nSQLite via the application driver; ANALYZE after seed, foreign_key_check empty. SQL timings include reading all returned columns and rows. Units: microseconds.")
	rows, err := db.Query(`SELECT name FROM sqlite_schema WHERE type='table' AND name NOT LIKE 'sqlite_%' ORDER BY name`)
	must(err)
	var names []string
	for rows.Next() {
		var name string
		must(rows.Scan(&name))
		names = append(names, name)
	}
	must(rows.Err())
	must(rows.Close())
	fmt.Println("\n|Populated table|Rows|\n|---|---:|")
	for _, name := range names {
		var count int
		must(db.QueryRow("SELECT count(*) FROM " + name).Scan(&count))
		if count > 0 {
			fmt.Printf("|%s|%d|\n", name, count)
		}
	}
	measureQueries(db)
	// The reservation is not the lookup above: it writes first, reads back and
	// commits, so it is timed through the real entry point on its own copy and
	// the published fixture keeps the row counts it was seeded with.
	reservation := filepath.Join(dir, "reservation.db")
	_, err = db.Exec(`VACUUM INTO ?`, reservation)
	must(err)
	measureReservation(reservation)
	var indexBytes int64
	err = db.QueryRow(`SELECT COALESCE(sum(pgsize),0) FROM dbstat
		WHERE name IN (SELECT name FROM sqlite_schema WHERE type='index')`).Scan(&indexBytes)
	if err == nil {
		fmt.Printf("\nAll baseline indexes: %d bytes (dbstat).\n", indexBytes)
	} else if strings.Contains(err.Error(), "no such table: dbstat") {
		fmt.Println("\nIndex bytes: not measured; this application SQLite build lacks dbstat.")
	} else {
		must(err)
	}
	for _, size := range []int{1, 2, 4, 8} {
		clone := filepath.Join(dir, fmt.Sprintf("pool-%d.db", size))
		_, err := db.Exec(`VACUUM INTO ?`, clone)
		must(err)
		measurePool(clone, size)
	}
	must(db.Close())
	stat, err := os.Stat(path)
	must(err)
	fmt.Printf("\nCheckpointed dataset: %d bytes.\n", stat.Size())
}

func inventoryRows() [][]string {
	file, err := os.Open("docs/database-redesign/queries.tsv")
	must(err)
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	must(err)
	return rows[1:]
}

// These query templates are directly executable from the source inventory.
// Resolve just the two raw SQL constants they concatenate, without evaluating Go.
func querySources() map[string]string {
	values := map[string]string{}
	for _, item := range []struct{ file, name string }{{"store", "joinedChannelColumns"}, {"automation_jobs", "claimableSelect"}} {
		src := contents("internal/channelstore/" + item.file + ".go")
		m := regexp.MustCompile("(?s)const " + item.name + " = `([^`]*)`").FindStringSubmatch(src)
		if m == nil {
			log.Fatalf("missing SQL constant %s", item.name)
		}
		values[item.name] = m[1]
	}
	out := map[string]string{}
	for _, row := range inventoryRows() {
		query := row[6]
		for name, value := range values {
			query = strings.ReplaceAll(query, "` + "+name+" + `", value)
		}
		out[row[0]] = strings.Trim(query, "` ")
	}
	return out
}

// Resolve string constants and concatenation only. Runtime filters and lists
// must be examined with actual bound values, never filled with guessed SQL.
func constantSQL(e ast.Expr, defs map[string]ast.Expr, depth int) (string, bool) {
	if depth > 20 {
		return "", false
	}
	switch v := e.(type) {
	case *ast.BasicLit:
		if v.Kind == token.STRING {
			value, err := strconv.Unquote(v.Value)
			return value, err == nil
		}
	case *ast.Ident:
		return constantSQL(defs[v.Name], defs, depth+1)
	case *ast.BinaryExpr:
		if v.Op == token.ADD {
			left, lok := constantSQL(v.X, defs, depth+1)
			right, rok := constantSQL(v.Y, defs, depth+1)
			return left + right, lok && rok
		}
	}
	return "", false
}

func inventoryPlans(db *sql.DB) {
	defs := map[string]ast.Expr{}
	files, err := filepath.Glob("internal/channelstore/*.go")
	must(err)
	for _, p := range files {
		if strings.HasSuffix(p, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), p, nil, 0)
		must(err)
		for _, decl := range file.Decls {
			group, ok := decl.(*ast.GenDecl)
			if !ok || group.Tok != token.CONST {
				continue
			}
			for _, spec := range group.Specs {
				v := spec.(*ast.ValueSpec)
				for i, expr := range v.Values {
					defs[v.Names[i].Name] = expr
				}
			}
		}
	}
	out := csv.NewWriter(os.Stdout)
	out.Comma = '\t'
	must(out.Write([]string{"ID", "SQL (whitespace normalized)", "Plan / limitation"}))
	plannable := regexp.MustCompile(`(?i)^(SELECT|UPDATE|INSERT|DELETE|WITH)\b`)
	for _, row := range inventoryRows() {
		var query, plan string
		expr, err := parser.ParseExpr(row[6])
		if err == nil {
			if value, complete := constantSQL(expr, defs, 0); complete {
				query = strings.TrimSpace(value)
			}
		}
		switch {
		case row[6] == "":
			plan = "transaction boundary"
		case query == "":
			plan = "runtime expression; see source and hot plans"
		case !plannable.MatchString(query):
			plan = "administrative statement"
		default:
			rows, err := db.Query("EXPLAIN QUERY PLAN "+query, make([]any, strings.Count(query, "?"))...)
			if err != nil {
				plan = "not prepared on v34: " + err.Error()
				break
			}
			var details []string
			for rows.Next() {
				var id, parent, unused int
				var detail string
				must(rows.Scan(&id, &parent, &unused, &detail))
				details = append(details, detail)
			}
			must(rows.Err())
			must(rows.Close())
			plan = strings.Join(details, "; ")
			if plan == "" {
				plan = "prepared; SQLite emitted no plan rows"
			}
		}
		must(out.Write([]string{row[0], strings.Join(strings.Fields(query), " "), plan}))
	}
	out.Flush()
	must(out.Error())
}

func measureQueries(db *sql.DB) {
	src := querySources()
	const publish = `SELECT id,user_id,account_id,idempotency_key,request_hash,destination_type,destination_id,status,result,error_code,created_at,updated_at FROM publish_operations WHERE user_id=? AND idempotency_key=? AND `
	// The reservation lookup as it is actually written: the unique key's own
	// COALESCE seeks the index, and the residual IS keeps a NULL account
	// distinct from an empty one.
	const shippedLookup = `SELECT id,user_id,account_id,idempotency_key,request_hash,destination_type,destination_id,status,result,error_code,created_at,updated_at FROM publish_operations WHERE user_id=? AND COALESCE(account_id,'')=? AND account_id IS ? AND idempotency_key=?`
	for _, q := range []struct {
		name, sql string
		args      []any
	}{
		{"Q-017 shared claim selection only", src["Q-017"], []any{"", "", "2026-02-01", "2026-02-01"}},
		{"Q-073 category members", src["Q-073"], []any{1, 1}},
		{"Q-159 global grants", src["Q-159"], []any{1}},
		{"Q-174 publish replay, pre-fix lookup", publish + "account_id IS ?", []any{1, "e39801", "a1"}},
		{"Q-174 publish replay, shipped lookup", shippedLookup, []any{1, "a1", "a1", "e39801"}},
		{"Q-213 ingest", src["Q-213"], []any{"a1", "fixture", 1}},
		{"Q-301 dispatch", src["Q-301"], []any{1}},
		{"Q-302 sources", src["Q-302"], []any{1}},
		{"Q-334 destinations", src["Q-334"], []any{1}},
		{"Q-017 experiment: earlier outstanding jobs", src["Q-017"], []any{"", "", "2026-02-01", "2026-02-01"}},
	} {
		// Vary only the predecessor probe in the last sample. Revert before
		// the pool sweep; this index is not part of the runtime schema.
		experiment := strings.Contains(q.name, "experiment:")
		if experiment {
			_, err := db.Exec(`CREATE INDEX bench_earlier ON automation_jobs(account_id,owner_user_id,job_type,target_id,id)
				WHERE paused=0 AND status IN ('pending','processing','retry_wait')`)
			must(err)
			_, err = db.Exec("ANALYZE bench_earlier")
			must(err)
		}
		fmt.Printf("\n## %s\n\n```sql\n%s\n```\n\n```text\n", q.name, q.sql)
		rows, err := db.Query("EXPLAIN QUERY PLAN "+q.sql, q.args...)
		must(err)
		for rows.Next() {
			var id, parent, unused int
			var detail string
			must(rows.Scan(&id, &parent, &unused, &detail))
			fmt.Printf("%d <- %d %s\n", id, parent, detail)
		}
		must(rows.Err())
		must(rows.Close())
		var times []time.Duration
		resultCount := 0
		for i := 0; i <= 120; i++ {
			start := time.Now()
			rows, err := db.Query(q.sql, q.args...)
			must(err)
			cols, err := rows.Columns()
			must(err)
			values := make([]any, len(cols))
			for j := range values {
				values[j] = new(any)
			}
			resultCount = 0
			for rows.Next() {
				must(rows.Scan(values...))
				resultCount++
			}
			must(rows.Err())
			must(rows.Close())
			if i > 0 {
				times = append(times, time.Since(start))
			}
		}
		fmt.Printf("```\n\n%d result rows; n=120, %s.\n", resultCount, percentiles(times))
		if experiment {
			_, err := db.Exec("DROP INDEX bench_earlier")
			must(err)
		}
	}
}

// measureReservation times one whole reservation on the store's own entry
// point: the write-first insert or the guarded reopen, the read back through
// the same transaction, and the commit that releases the write lock. A
// standalone read is one statement of that and does not measure what a
// publisher waits in.
func measureReservation(path string) {
	store, err := channelstore.Open(path, channelstore.Options{})
	must(err)
	defer store.Close()
	ctx := context.Background()
	user, err := store.CreateUser(ctx, "Bench", "bench", "not-a-password-hash", true)
	must(err)
	account, err := store.Create(ctx, channelstore.Account{
		ID: "acc_" + strings.Repeat("b", 26), OwnerUserID: user.ID,
		ServerKey: "official", NetworkType: channelstore.NetworkTelegram,
		RemoteUserID: 991, RemoteUsername: "bench",
		Status: channelstore.AccountStatusConnected,
	})
	must(err)
	request := func(key string) channelstore.PublishOperation {
		return channelstore.PublishOperation{
			UserID: user.ID, AccountID: account.ID, IdempotencyKey: key,
			RequestHash: "bench-body", DestinationType: "telegram", DestinationID: "official:123",
		}
	}
	const samples = 120
	firsts, replays, retries := []time.Duration{}, []time.Duration{}, []time.Duration{}
	for i := 0; i <= samples; i++ {
		key := fmt.Sprintf("bench-key-%d", i)
		at := time.Now()
		op, created, err := store.BeginPublishOperation(ctx, request(key))
		must(err)
		if !created {
			log.Fatalf("fresh key %q did not create a reservation", key)
		}
		first := time.Since(at)

		at = time.Now()
		_, created, err = store.BeginPublishOperation(ctx, request(key))
		must(err)
		if created {
			log.Fatalf("in-flight key %q started a second attempt", key)
		}
		replay := time.Since(at)

		must(store.FinishPublishOperation(ctx, op.ID, channelstore.PublishFailed, "", "bench"))
		at = time.Now()
		retried, created, err := store.BeginPublishOperation(ctx, request(key))
		must(err)
		if !created || retried.ID != op.ID {
			log.Fatalf("failed key %q did not reopen its own row", key)
		}
		retry := time.Since(at)
		must(store.FinishPublishOperation(ctx, op.ID, channelstore.PublishSucceeded, "{}", ""))

		if i == 0 {
			continue // warm up, like the SQL samples above
		}
		firsts, replays, retries = append(firsts, first), append(replays, replay), append(retries, retry)
	}
	fmt.Printf("\n## Full publish reservation (BeginPublishOperation)\n\n"+
		"n=%d each; one call is the whole reservation — write-first insert or guarded reopen, read back and commit.\n\n"+
		"|Reservation|Timing|\n|---|---|\n|new key, the one executor|%s|\n|same key in flight, replay|%s|\n|failed key reopened, one retry|%s|\n",
		samples, percentiles(firsts), percentiles(replays), percentiles(retries))
}

func percentiles(times []time.Duration) string {
	sort.Slice(times, func(i, j int) bool { return times[i] < times[j] })
	us := func(p float64) float64 {
		return float64(times[int(math.Ceil(p*float64(len(times))))-1]) / float64(time.Microsecond)
	}
	return fmt.Sprintf("p50 %.2f / p95 %.2f / p99 %.2f µs", us(.50), us(.95), us(.99))
}

func measurePool(path string, size int) {
	db := openDB(path, size)
	defer db.Close()
	// Eight callers; every tenth request appends a sample. A one-statement
	// autocommit write includes lock wait and commit, unlike an in-tx timer.
	const callers, rounds = 8, 250
	var wg sync.WaitGroup
	var samples [callers][]time.Duration
	var writes [callers][]time.Duration
	var busy [callers]int
	start := make(chan struct{})
	for worker := range callers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for i := range rounds {
				at := time.Now()
				var err error
				if i%10 == 0 {
					stamp := time.Unix(1800000000+int64(worker*rounds+i), 0).UTC().Format(time.RFC3339)
					_, err = db.Exec(`INSERT INTO connection_telemetry_samples(account_id,sampled_at,state) VALUES('a1',?,'connected')`, stamp)
					writes[worker] = append(writes[worker], time.Since(at))
				} else {
					var id int
					err = db.QueryRow(`SELECT id FROM managed_channels WHERE account_id=? AND channel_id=?`, fmt.Sprintf("a%d", 1+(worker*rounds+i)%200), 1+i%20).Scan(&id)
				}
				if err != nil {
					if !strings.Contains(err.Error(), "SQLITE_BUSY") {
						log.Fatal(err)
					}
					busy[worker]++
				}
				samples[worker] = append(samples[worker], time.Since(at))
			}
		}()
	}
	at := time.Now()
	close(start)
	wg.Wait()
	duration := time.Since(at)
	var all, written []time.Duration
	var busyCount int
	for i := range callers {
		all = append(all, samples[i]...)
		written = append(written, writes[i]...)
		busyCount += busy[i]
	}
	wal, err := os.Stat(path + "-wal")
	must(err)
	at = time.Now()
	var blocked, pages, done int
	must(db.QueryRow("PRAGMA wal_checkpoint(PASSIVE)").Scan(&blocked, &pages, &done))
	checkpoint := time.Since(at)
	fmt.Printf("\nPool %d: %s; writes %s; %d busy; %.0f SQL ops/s; WAL %d bytes; passive checkpoint %v (%d/%d pages, busy flag %d).\n",
		size, percentiles(all), percentiles(written), busyCount, float64(len(all)-busyCount)/duration.Seconds(), wal.Size(), checkpoint, done, pages, blocked)
}
