# Running the multi-account runtime

The runtime is one binary in two process modes:

- `telesync daemon` — supervises worker processes and serves the public HTTP API.
- `telesync worker --account <account_id>` — one process and private socket per
  user-owned account.
- `telesync worker --key <client>` — legacy configured-client worker during
  migration.

One-shot commands include `telesync config validate`, `telesync admin`, and
`telesync version`. `telesync auth --key <client>` is retained for legacy
configured-client authorization; personal accounts are connected through the
authenticated panel/API.

## Build

```bash
make build
./bin/telesync version
```

For an API-only development binary, use `go build -o telesync ./cmd/telesync`;
without build metadata its version output is `development`.

## Configure

Copy [`telesync.example.json`](telesync.example.json), edit it, and export the
variables it names:

```bash
export TELESYNC_CONFIG="$PWD/telesync.json"
export OFFICIAL_API_HASH=...          # the value for app_hash_env
export OFFICIAL_PHONE=+15551234567    # optional; auth prompts when unset
export THE_CAT_API_HASH=...
# Set a stable account-session key from a secret manager before users log in.
export TELESYNC_JWT_SECRET='<stable secret from a secret manager>'
export TELESYNC_SESSION_ENCRYPTION_KEY='<base64-encoded 32-byte key>'
```

The example is written for the container: its paths under `/data` and
`/run/secrets` exist only in the image. On a host, point `runtime.*` at local
directories and replace `encryption_key_path` with
`"encryption_key_env": "TELESYNC_WORDPRESS_KEY"` (or drop the `wordpress`
block to leave WordPress routes answering 503), or validation will report the
missing files.

Never put the hash itself in the JSON file. Validate:

```bash
telesync config validate
telesync config validate --json    # {"clients":["official","the-cat"],"valid":true}
```

Exit codes: `0` valid, `1` invalid file, `2` usage error (e.g. no config path).

## Back up, restore, or clear the database

The SQLite database is `<runtime.data_dir>/channels.db`, relative to the
configuration file when `runtime.data_dir` is relative. Database maintenance
commands use the same configuration selection as the daemon and refuse to run
while the daemon holds the persistence lock.

```bash
telesync database backup ./channels-backup.db
telesync database restore ./channels-backup.db --yes
telesync database delete --yes
```

Backups are SQLite-consistent snapshots, are created with private file
permissions, and do not overwrite an existing destination. Restore validates and
stages the backup before replacing the configured database. Restore and delete
require `--yes` because they replace or clear database contents.

Delete clears SQLite application records while preserving the database file and
schema. It does not delete sessions, peer caches, avatar caches, or other files
outside SQLite. Because user records are cleared too, run `telesync admin` to
create an administrator again if needed.

## Personal accounts and legacy client authorization

Personal accounts are added from the panel after the first administrator exists.
Configure `accounts.session_encryption_key_env` (or its file equivalent) and
provide a stable AES-256 key before connecting an account. Generate a key once
with `openssl rand -base64 32`, store it in a secret manager, and back it up
securely with the database. Losing or replacing the key prevents opening the
saved account sessions. See
[`MIGRATION-V0.0.5.md`](MIGRATION-V0.0.5.md) before upgrading existing data.

The following command is for legacy configured-client compatibility only:

```bash
telesync auth --key official
telesync auth --key the-cat
```

The command validates that client's configuration, connects using **that
client's** credentials and datacenter settings, prompts for the phone number,
login code and two-step password (no echo), saves the session to that client's
`session_path`, then re-checks the session. It reports success only if the
account really is signed in. Session data, codes and passwords are never
printed.

The whole attempt is bounded by `--timeout` (default `5m`) so an unreachable
endpoint fails with "authentication timed out … before the connection became
ready" instead of retrying forever. Auth-key generation can take 10–15 s against
a slow endpoint, so do not set it far below a minute.

## Run

```bash
telesync daemon
```

Logs go to stderr and identify the account or legacy client:

```
supervisor: account=account_example: started pid=4242
worker: account=account_example pid=4242 socket=/…/run/account_example.sock started
supervisor: account=account_example: ready
daemon: listening on 127.0.0.1:8080
```

Workers are separate processes. Personal-account workers use
`telesync worker --account <account_id>`; legacy workers use
`telesync worker --key <client>`. The daemon:

- starts one worker per account (and, during migration, per enabled legacy
  client), never two for the same identity;
- waits for the worker's socket to answer `/health` before calling it ready;
- probes each running worker's socket every 30 s while it runs, and replaces a
  process that stops answering three consecutive probes (a wedged process is
  not healthy just because it exists); a worker that is merely disconnected from
  Telegram still answers its socket, so this never restarts it for that;
- restarts on an unexpected exit with exponential backoff (+25% jitter), from
  `restart_initial_delay` up to `restart_max_delay`;
- gives up after `max_restart_attempts` consecutive failures and leaves that
  worker `failed` while the others keep running;
- resets the budget once a worker has stayed ready for twice the initial delay;
- removes a stale `.sock` file, but never deletes a non-socket file at that path;
- on SIGINT/SIGTERM: stops accepting HTTP, sends SIGINT to every worker, waits
  `shutdown_timeout`, then kills anything still running.

A legacy configured-client worker writes its session on the way down and exits
only after its client goroutine has finished, so shutdown does not truncate that
session file. Personal-account sessions are sealed in the database.

### What does *not* trigger a restart

- A single failed Telegram API request — that is a request error, returned to the
  caller.
- A dropped connection — gotd reconnects in the background; the worker stays up
  and reports `disconnected`/`starting`.
- A missing or revoked session — the worker stays up in `needs_auth`. It is not
  restarted in a loop; reconnect a personal account from the panel, or use
  `telesync auth --key <client>` for a legacy configured client.

A restart happens only when the **process** exits or never becomes ready.

## Inspect

```bash
curl -s localhost:8080/healthz
TOKEN=$(curl -s -X POST localhost:8080/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"<your-password>"}' | jq -r .access_token)
curl -s -H "Authorization: Bearer $TOKEN" localhost:8080/api/v1/auth/me | jq
curl -s -H "Authorization: Bearer $TOKEN" localhost:8080/api/v1/telegram/accounts | jq
curl -s -H "Authorization: Bearer $TOKEN" \
  'localhost:8080/api/v1/telegram/accounts/<account-id>/channels?page=1&per_page=20' | jq
```

API routes require a bearer token.
The token lasts `api.jwt.token_ttl` (one hour by default); log in again when it
expires — `401` with `WWW-Authenticate: Bearer … error="invalid_token"`. Create
the first account with `telesync admin` (it asks for the username and password);
see [API_V1.md](API_V1.md#initial-administrator) and
[api/local/users.md](api/local/users.md#the-first-account-created-with-the-cli).

Worker sockets answer the same operations privately:

```bash
curl --unix-socket run/official.sock http://worker/health | jq
```

## Stop

`Ctrl-C`, or `kill -INT <daemon pid>`. The daemon stops HTTP, then interrupts the
workers, then waits. Do not `kill -9` the daemon as a first resort: workers would
be orphaned. If the daemon is already gone, `kill -INT` the `telesync worker`
processes; a leftover socket is cleaned up on the next start.

## Files and permissions

| path | mode | contents |
| --- | --- | --- |
| `run_dir` | `0700` | worker sockets only |
| `run_dir/<identity>.sock` | `0600` | private worker RPC |
| `session_dir` | `0700` | legacy configured-client session files |
| `session_dir/<key>.json` | `0600` | legacy MTProto credentials |

Personal-account sessions are sealed in the SQLite database. Protect and back up
the database and its encryption key together. Legacy session files are
credentials; back them up encrypted. Do not place `run_dir` or `session_dir`
inside a web-served directory.

## Limits worth knowing

- Numeric page numbers are an adapter over Telegram's offset/message-id
  pagination. Channel pages come from a 60-second dialog snapshot; message pages
  use a bounded (64-entry) per-channel cursor cache. Deep pages restart from the
  newest page when the worker has no cursor. Details in
  [api/pagination.md](api/pagination.md).
- Custom-server support rests only on what was verified against the real backend
  (see `.agents/memory/GOTD_NOTES.md`): `invokeWithLayer`, a no-op update
  handler, one datacenter, intermediate transport. No other behaviour is
  assumed.
- Configuration changes need a restart. There is no hot reload.

## Automatic reconnection

A client that cannot reach Telegram keeps trying on its own, with no restart and
no manual step:

- `runtime.reconnect` sets the retry interval in **whole seconds**
  (`"reconnect": 1` = every second, `"reconnect": 60` = every minute). The
  default is `10`. This matters on a filtered network: the link can be absent
  for minutes and come back the moment a tunnel is up.
- The worker logs one line per transition, on the daemon's stderr:

  ```
  telegram: client official: connecting to Telegram production
  telegram: client official: connected to Telegram production
  telegram: client official: disconnected from Telegram production (connection lost after 12m3s); reconnecting
  telegram: client official: still not connected after 10s; reconnecting with a fresh client
  ```

  Lines carry the client key and the endpoint only — never a hash, phone or
  session.
- gotd retries on its own; on top of that, if a client is still not connected
  after one interval, the whole client is rebuilt (a fresh DNS lookup and dial),
  because a long outage can leave it retrying an address that no longer works.
  A connected client is never rebuilt.
- An account that needs authorization is reported once and is not treated as a
  failed connection. Reconnect personal accounts from the panel; legacy clients
  can be authorized with `telesync auth --key <client>`.
