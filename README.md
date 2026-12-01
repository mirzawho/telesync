# telesync

A multi-account runtime for Telegram MTProto clients.

It runs **one supervised worker process per connected Telegram account** and
serves a JSON HTTP API:

```
HTTP client → daemon (public API) → account worker → Telegram MTProto
```

- Official clients use Telegram production defaults (gotd's bundled datacenter
  list, resolver and RSA keys).
- Custom clients use an explicit host, port, datacenter ID, RSA public key,
  transport and routing policy, and never fall back to official Telegram.
- Adding a client is a configuration edit, not a code change.

telesync is a Telegram **content management and distribution** system. The
acquire → manage → read path is done: it reads channel content, records the
channels you join, files them into categories, and registers WordPress sites as
publishing destinations. The select → prepare → publish path is implemented:
a source message can be prepared as an outgoing post and sent to a Telegram
destination channel or registered as a WordPress post. **Publishing is
implemented but not live-verified against real Telegram or a real WordPress
site.** Reading never marks messages as read; publishing is always an explicit
user action. The status of every capability is the matrix in
[PROJECT_BRIEF.md](PROJECT_BRIEF.md#9-implementation-status).

v0.0.5 introduces **user-owned Telegram/Cat accounts**. Each user connects their
own account; channels, workers and background work are scoped to that account,
and Telegram sessions are sealed with AES-256-GCM. The upgrade performs a
forward-only data migration; review
[docs/MIGRATION-V0.0.5.md](docs/MIGRATION-V0.0.5.md) before upgrading an
installation with existing data.

v0.0.4 added a **channel explorer**: browse a channel's history in the panel,
compose a new message or an attachment and send it, edit or delete an existing
message, and publish a message or a native album onward. Sends and edits are
**asynchronous** — the API answers `202` with an operation id and
`GET .../messages/send/{operation_id}` (or `.../messages/{id}/edit/{operation_id}`)
reports the outcome, so nothing is sent inside the request. A recording goes out
as a real Telegram voice message. See [docs/VERIFYING-MEDIA-PUBLISH.md](docs/VERIFYING-MEDIA-PUBLISH.md)
for the media kinds and their wire shapes.

v0.0.3 added **background automation**: new messages in a managed channel become
durable events that drive outbound **webhooks** and per-channel publishing
**workflows** (optionally polished by an OpenAI-compatible model first), with no
browser open and no HTTP request made. See [docs/AUTOMATION.md](docs/AUTOMATION.md).
`telesync serve-webhook` runs a local receiver for testing deliveries.

The binary also carries the admin panel at `/admin`: `make build` builds it and
folds it in, so one process serves the panel, its API and the documentation.

Start with:

- [docs/RUNTIME.md](docs/RUNTIME.md) — build, authenticate, run, inspect, stop.
- [docs/CONFIGURATION.md](docs/CONFIGURATION.md) — the JSON schema and rules.
- [API reference](docs/openapi.yaml) — the OpenAPI contract served with Scalar
  at `GET /docs`; the raw YAML is public at `GET /docs/openapi.yaml`.
- [PROJECT_BRIEF.md](PROJECT_BRIEF.md) — the product (roles, workflows, domain
  glossary), the implementation status of every capability, and the open
  decisions.

## Quick start

```bash
make build          # the panel, then ./bin/telesync (needs node for the panel)
# or, API only, without a panel embedded:
go build -trimpath -o bin/telesync ./cmd/telesync

# no config yet? running the binary with no arguments (or any runtime command)
# writes a starter at ~/.telesync/config.json and tells you its path:
./bin/telesync

# fill in app_id and set api.jwt.secret_env plus
# accounts.session_encryption_key_env in ~/.telesync/config.json, then export:
export OFFICIAL_API_HASH=...
export OFFICIAL_PHONE=+15551234567
export TELESYNC_JWT_SECRET='<stable secret from a secret manager>'
export TELESYNC_SESSION_ENCRYPTION_KEY='<stable base64-encoded 32-byte key>'

./bin/telesync config validate
./bin/telesync admin                    # create the first administrator
./bin/telesync daemon
```

Configure `api.jwt.secret_env` and `accounts.session_encryption_key_env` to name
these variables. Generate the session key once with `openssl rand -base64 32`
and keep it stable: losing or replacing it prevents opening saved sessions. See
[docs/MIGRATION-V0.0.5.md](docs/MIGRATION-V0.0.5.md) and
[docs/CONFIGURATION.md](docs/CONFIGURATION.md). The legacy `auth --key` command
is for configured-client compatibility and migration, not personal-account
login.

Each client reconnects on its own when the network drops. `"reconnect": 10`
inside `runtime` is the retry interval in seconds (the default); a client kept
off the network — a filtered link, a VPN that is not up yet — comes back as soon
as it is reachable, and every connect/disconnect is logged.

The configuration lives at `$HOME/.telesync/config.json` unless `--config` or
`TELESYNC_CONFIG` names another path. Only the default location is created
automatically; a path you name yourself must already exist.

Open http://127.0.0.1:8080/admin and sign in with the account `telesync admin`
created. The panel's API, the documentation and health are under `/admin` too:

```bash
curl -s localhost:8080/admin/healthz
TOKEN=$(curl -s -X POST localhost:8080/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"<your-password>"}' | jq -r .access_token)
curl -s -H "Authorization: Bearer $TOKEN" localhost:8080/api/v1/telegram/accounts | jq
curl -s -H "Authorization: Bearer $TOKEN" \
  'localhost:8080/api/v1/telegram/accounts/<account-id>/channels?page=1&per_page=20' | jq
```

Account-scoped routes require a bearer token. `join` records the channel in the
local SQLite database; reads do not mark messages read. Full behavior and route
contracts: the [OpenAPI reference](docs/openapi.yaml) and
[docs/CHANNELS.md](docs/CHANNELS.md).

## Requirements

- Go 1.27.3+ (matches `go.mod`), or Docker.
- Official Telegram API credentials from <https://my.telegram.org/apps>, passed
  as environment variables.
- For a custom client: the backend's host, port, datacenter ID, and its RSA
  **public** key in PEM form.

## Commands

| Command | Purpose |
| --- | --- |
| `telesync config validate [--json]` | validate the configuration file; no network |
| `telesync database backup <destination>` | create a private SQLite snapshot |
| `telesync database restore <backup> --yes` | replace the configured database from a backup |
| `telesync database delete --yes` | clear SQLite records, preserving the file and schema |
| `telesync admin` | create an administrator (asks for username and password; every permission) |
| `telesync hash-password` | print an Argon2id hash of the password read from stdin |
| `telesync version` | print the version embedded in this executable |
| `telesync auth --key <client>` | legacy configured-client authorization; not personal-account login |
| `telesync daemon` | supervise account/legacy workers and serve the API |
| `telesync worker --account <id>` | one personal-account worker; started by the daemon |
| `telesync worker --key <client>` | one legacy configured-client worker |

Database commands operate on `<runtime.data_dir>/channels.db` from the selected
configuration (`--config` or `TELESYNC_CONFIG`). Restore and delete are
destructive and require `--yes`. Delete clears SQLite records but preserves the
database file and schema; session, peer-cache and avatar-cache files are not
removed. Run `telesync admin` afterward to create an administrator again if
needed.

Exit codes: `0` success, `1` failure (invalid config, failed auth, daemon error),
`2` usage error.

## Configuration

One JSON file, named by `TELESYNC_CONFIG` or `--config`. It holds no secret
values: `app_hash_env` and `phone_env` name environment variables. Relative
paths resolve against the configuration file's directory.

```json
{
  "api":    {"listen_addr": "127.0.0.1:8080", "request_timeout": "30s",
             "jwt": {"secret_env": "TELESYNC_JWT_SECRET"}},
  "runtime": {"run_dir": "./run", "session_dir": "./data/sessions"},
  "accounts": {"session_encryption_key_env": "TELESYNC_SESSION_ENCRYPTION_KEY"},
  "clients": [
    {"key": "official", "type": "official", "app_id": 123456,
     "app_hash_env": "OFFICIAL_API_HASH", "phone_env": "OFFICIAL_PHONE"}
  ]
}
```

Full schema and validation rules: [docs/CONFIGURATION.md](docs/CONFIGURATION.md).
A complete sample: [docs/telesync.example.json](docs/telesync.example.json).

### Custom client RSA public key

Put the backend's PEM-encoded **public** key at the path named by
`server.rsa_public_key_path`:

```bash
openssl rsa -pubout -in server_private.pem -out secrets/the-cat-rsa-public.pem
```

An empty, missing or malformed key is a hard error. telesync never substitutes
Telegram's bundled keys, and never falls back to official endpoints.

## Sessions

Personal-account sessions are sealed with AES-256-GCM in the application
database. Back up the database and the stable `TELESYNC_SESSION_ENCRYPTION_KEY`
securely together; without that key, saved sessions cannot be opened.

Legacy configured-client session files use `<session_dir>/<key>.json`, mode
`0600` inside a `0700` directory. They are authentication credentials:

- Back them up encrypted; a copied session grants account access.
- Never copy a session between keys or machines.
- `telesync auth --key <key>` re-authorizes a legacy configured client.
- They are git-ignored and excluded from Docker images and build context.

A worker whose session is missing or revoked stays up reporting `needs_auth`; it
is never restarted in a loop.

## Docker

```bash
docker compose up --build
```

The image includes a no-client bootstrap, so this starts the daemon without
`telesync.json`, `.env`, or Telegram credentials. Open
http://localhost:8080/admin to view the panel. The empty bootstrap has no login
and is published on host loopback only; it is not exposed to LAN interfaces. It does
**not** connect to Telegram. Sessions and runtime data persist in the `sessdata`
named volume. To configure Telegram accounts or a custom backend, provide a
real configuration, credentials, and a session-encryption key as described in
[`docs/CONFIGURATION.md`](docs/CONFIGURATION.md); custom backend keys belong
under `secrets/` and are never baked into the image.

## Continuous integration and releases

`.github/workflows/ci.yml` validates the project (gofmt, vet, tests, docs,
frontend typecheck and tests) and builds the Docker image, **pushing it to
GHCR**:

| trigger | image tags |
| --- | --- |
| push to a branch, `workflow_dispatch` | `ghcr.io/mirzawho/telesync:development` |
| git tag `v*` | `ghcr.io/mirzawho/telesync:<tag>` and `:production` |
| pull request | built only, not pushed |

It needs no credential beyond the run's own `GITHUB_TOKEN`
(`permissions: packages: write`) and deploys nothing. The image version in the
panel comes from the tag (`--stamp`), so a version only appears on a tagged
build. A `v*` tag also publishes Docker images to GHCR; pushing a tag is a
publication action, not merely a validation run.
This workflow does not create a GitHub Release or downloadable cross-platform
binary artifacts.

Local equivalents:

```bash
make check     # gofmt, go vet, Go & panel-tooling tests, docs current, build
make build     # panel + docs + ./bin/telesync
```

## Versions

`web/apps/web/package.json` is the version source used by the panel and build.
The version script also stamps the executable at build time. The no-tag form
updates the version without creating a tag; the ordinary form also creates a
local Git tag at `HEAD`. Pushing a `v*` tag starts the CI workflow, which pushes
Docker images to GHCR.

```bash
make version VERSION_ARG='v0.0.5 --no-tag' # update version without creating a tag
make build                                  # panel + executable
./bin/telesync version                     # telesync 0.0.5
```

Create and push the release tag only after reviewing the committed release
contents and CI publication settings.

## Testing

```bash
make check       # gofmt, go vet, go test, panel-tooling tests, docs current, build
# or the individual checks:
gofmt -l .
go vet ./...
go test ./...
go build ./...

# panel build tooling (version stamping)
node --test web/scripts/version.test.mjs

# frontend (npm, from web/)
cd web && npm run typecheck
cd web/apps/web && npm test
cd web && npm run build   # or make panel for build + embed into the binary
```

The Go suite needs no credentials and no network. `internal/runtime/e2e_test.go`
drives the whole chain — gateway HTTP → worker RPC → a real MTProto handshake
against an in-process `tgtest` server — over `net.Pipe`.

Tests that bind sockets skip where binding is denied (some sandboxes). A skip is
not a pass; report it as unverified.

## Troubleshooting

- **`client "x": app_hash_env names X_HASH, which is not set`** — export the
  variable before starting the daemon. The config names variables; it never holds
  values.
- **`api.listen_addr ... is not loopback; set api.jwt.secret_env`** — exposing the
  API is an explicit decision. Set the JWT signing key, or bind loopback.
- **`401 unauthorized` on every request** — log in at `POST /api/v1/auth/login`
  and send the token. Without a configured `api.jwt.secret_env` there is no
  login, and only the loopback operator token (if configured) works.
- **No account exists yet** — run `telesync admin`; it asks for a username and
  password and creates a full administrator. See
  [docs/API_V1.md](docs/API_V1.md#initial-administrator).
- **`needs_auth` in `/health`** — reconnect a personal account from the panel;
  for a legacy configured client, run `telesync auth --key <client>`.
- **`worker_unavailable` / `503`** — the worker socket does not answer. Check the
  daemon log for the restart reason.
- **`refusing to connect to DC n`** — the backend redirected the client to a
  datacenter other than `server.dc_id`. Fix the backend or its DC id; only use
  `"routing": "map-all"` if the backend genuinely serves every DC ID.
- **`CDN connections are not supported`** — a custom client will never fall back
  to Telegram's CDN hosts.
- **Auth times out** — TCP or the handshake never finished. Check reachability,
  then `server.transport`, then the RSA public key; retry with a larger
  `--timeout`.
