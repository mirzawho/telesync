# Runtime catalog

Baseline `e0b70d941e05a9362da36a55bb3b026f9277f7d6`. No `*.db`, `*.sqlite`, or `*.sqlite3` file was found in the checkout. `tools/inspect.go -fresh` created an exclusive directory and called `channelstore.Open`, executing the same runner as the application. The [catalog](catalog.json) is the result of querying the database, not parsing Go migrations.

|Observation|Value|
|---|---|
|Driver / `sqlite_version()`|modernc.org/sqlite v1.34.5 / SQLite 3.46.0|
|Recorded versions|1 through 34|
|Objects before ANALYZE|40 tables including `schema_version` and `sqlite_sequence`; 101 indexes including implicit indexes; 8 triggers; 0 views|
|Journal|WAL|
|Inspection connection|`foreign_keys=1`, `busy_timeout=5000` ms; read-only, one read transaction|
|Application open|`internal/channelstore/store.go:121–129` sets both pragmas per connection and `MaxOpenConns(1)`. FK/timeout are connection settings, not properties inferred from the file.|
|`foreign_key_check`|Empty on fresh v34 **and** populated synthetic workload|

Each object has `type/name/tbl_name/sql`. Each table has the complete `table_info`, `table_xinfo`, `index_list`, `foreign_key_list`. Each index has `index_xinfo`, including expression, collation and auxiliary rowid entries. See [relational keys](catalog-keys.md) for a readable projection. DDL `NULL` on an implicit index is normal.

From repository root:

```sh
scratch=$(mktemp -d)
go run docs/database-redesign/tools/inspect.go -fresh "$scratch/fresh" > "$scratch/fresh.json"
go run docs/database-redesign/tools/inspect.go -copy "$scratch/fresh/catalog.db" > "$scratch/copy.json"
python3 docs/database-redesign/tools/catalog_report.py compare --catalog "$scratch/fresh.json" --other "$scratch/copy.json"
```

For an actual deployment, use `-copy` on a private consistent backup, never `Open` on the original. The report emits schema metadata and FK-check locators; it does not select session, message, credential, or sample payloads. A database with a different migration ledger must be investigated rather than migrated just to inspect it.
