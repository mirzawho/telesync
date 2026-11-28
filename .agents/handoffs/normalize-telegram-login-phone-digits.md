---
task_id: normalize-telegram-login-phone-digits
title: Normalize Persian digits in Telegram login phone numbers
status: VERIFYING
created: 2026-11-28
updated: 2026-11-28
baseline_commit: 053a02791a90de7defd51391172d88cf0c51cd39
approval: granted (by user, 2026-11-28)
---

# Normalize Persian digits in Telegram login phone numbers

## A. Metadata

See frontmatter. The user approved this handoff on 2026-11-28; implementation
and validation outcomes are recorded below.

## B. Requirements

### Problem

The login-attempt API accepts a phone number containing Persian digits but
forwards it unchanged. The account-auth service then passes it to MTProto.
Configured client phone numbers use `appconfig.NormalizePhone`, which currently
strips common formatting but does not convert Persian digits. Both paths can
therefore send non-ASCII numerals to Telegram.

### Desired behavior

- Convert Persian digits `۰۱۲۳۴۵۶۷۸۹` to ASCII `0123456789` before a phone number
  reaches Telegram.
- Apply the same idempotent normalization to phone-login attempts and
  config-based/CLI login.
- Keep ASCII digits and existing `+`, spaces, dashes, parentheses, and dots
  behavior intact; do not change verification codes, passwords, or unrelated
  numeric inputs.
- Keep the phone transient and masked as before; never log or return the full
  number.

### Acceptance criteria

- [x] The login-attempt HTTP route passes ASCII digits to the login service when
      the request contains Persian digits.
- [x] The shared account-auth service passes ASCII digits to MTProto even when
      called directly.
- [x] Config-based login normalization converts Persian digits while preserving
      current separator stripping and ASCII input behavior.
- [x] OpenAPI/request documentation describes accepted Persian phone digits.
- [x] Existing masking, ownership, login state transitions, and client isolation
      remain unchanged.

### Out of scope

- Changing login routes, request/response shapes, or error statuses.
- Translating verification codes, passwords, or arbitrary numeric fields.
- Phone-number validity/country-code policy or normalization of other scripts.

## C. Code discovery

### Relevant files

| Path | Role |
| --- | --- |
| `internal/gateway/telegram_accounts.go` | `startLogin` decodes `phone_number` and forwards it in `accountauth.StartRequest`. |
| `internal/accountauth/service.go` | `Service.Start` stores the masked phone and transiently forwards the full value to `MTProtoAuth.StartCode`. |
| `internal/appconfig/config.go` | `NormalizePhone` currently removes spaces, dashes, parentheses and dots; config loading uses it for literal and environment-sourced phones. |
| `internal/login/login.go`, `internal/gotdclient/auth.go` | Config-based CLI login consumes the resolved client phone. |
| `internal/gateway/login_phone_normalization_test.go` | New HTTP regression test. |
| `internal/accountauth/service_test.go` | New direct service-to-MTProto regression test. |
| `internal/appconfig/phone_normalization_test.go` | New config normalization regression test. |
| `docs/openapi.yaml` | Standalone API contract description for login `phone_number`. |

### Symbols and contracts

- `Server.startLogin()` currently forwards `req.Phone` unchanged.
- `accountauth.Service.Start()` currently masks and transiently stores the
  supplied phone before `Connect()` calls `StartCode`.
- `appconfig.NormalizePhone()` is an existing formatting normalizer, used by
  config resolution; it does not currently translate Unicode numerals.
- `internal/login` / `gotdclient` use the configured phone path rather than an
  additional HTTP route.

### Dependencies and call paths

- HTTP JSON → `Server.startLogin()` → `accountauth.Service.Start()` →
  `MTProtoAuth.StartCode()` → Telegram.
- Config literal/environment phone → `appconfig.NormalizePhone()` →
  `profile.Spec.Phone` → `internal/login` → gotd auth flow.

### Graphify findings

- Initial `graph_stats`: 12,408 nodes, 57,031 edges, 32 communities.
- Targeted graph queries located the login-attempt request/service flow,
  frontend wizard, and phone input in appconfig. Graph results guided source
  reads; the extensive dirty tree means exact graph freshness against HEAD is
  unverified.
- Source reads verified the call paths above. The existing login API redesign
  handoff is already implemented and `VERIFYING`; this is a separate input
  normalization behavior.

### Constraints that apply

- Prepare workflow: add tests first, verify genuine Red, write this handoff, and
  stop without production changes.
- Preserve full-phone secrecy and existing masking; do not alter auth state or
  account/server ownership.
- HTTP contract documentation must stay synchronized with gateway behavior.
- The worktree contains extensive pre-existing changes and generated files;
  preserve all unrelated work.

### Unknowns / risks

- Whether to normalize only Persian digits or also Arabic-Indic digits is not
  required by the request; this handoff scopes conversion to Persian digits.
- Any broader Unicode digit conversion could accept inputs the owner did not
  request and is not proposed.
- The normal Go gateway package has an unrelated untracked hardware test that
  references missing types; focused gateway verification used a temporary
  overlay excluding only that test.

## D. Implementation plan

1. **Add a small shared phone-normalization helper** — translate Persian
   numerals to ASCII, preserve other characters, and keep normalization
   idempotent. Reuse it rather than adding separate digit maps in each layer.
2. **`internal/appconfig/config.go`** — integrate the helper into
   `NormalizePhone`, preserving its existing separator behavior for both
   literal and environment-based client phones.
3. **`internal/accountauth/service.go`** — normalize `StartRequest.Phone` before
   masking, transient storage, and the MTProto call so direct service callers
   receive the same behavior.
4. **`internal/gateway/telegram_accounts.go`** — normalize the decoded HTTP
   phone before forwarding it, so all login-attempt API consumers use the
   canonical ASCII representation at the boundary.
5. **Tests and contract** — make the three new tests in §E pass; add a focused
   OpenAPI assertion and document Persian-digit acceptance in the existing
   `phone_number` description. No route or schema shape changes.
6. **Validation** — run focused appconfig/accountauth/gateway tests, focused
   OpenAPI tests, relevant regressions, formatting, build, and diff checks.
   Preserve and report unrelated dirty-tree failures rather than broadening
   scope.

### Must not change

- API paths, methods, DTO shapes, permissions, login states, or Telegram server
  selection.
- Verification code/password handling or account ownership.
- Phone masking, transient-secret handling, or gotd routing/isolation.
- Existing uncommitted source, documentation, or embedded assets unrelated to
  this task.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `internal/gateway/login_phone_normalization_test.go` | `TestLoginStartNormalizesPersianPhoneDigits` | Assert the HTTP login-attempt API passes ASCII digits to its login service. | PASS with narrow overlay | `go test -overlay=<temporary-overlay> ./internal/gateway -run '^TestLoginStartNormalizesPersianPhoneDigits$' -count=1` |
| `internal/accountauth/service_test.go` | `TestPhoneLoginNormalizesPersianDigitsBeforeMTProto` | Assert direct account-auth calls pass ASCII digits to MTProto. | PASS | `go test ./internal/accountauth -run '^TestPhoneLoginNormalizesPersianDigitsBeforeMTProto$' -count=1` |
| `internal/appconfig/phone_normalization_test.go` | `TestNormalizePhoneConvertsPersianDigits` | Assert configured phone normalization translates digits and retains separator behavior. | PASS | `go test ./internal/appconfig -run '^TestNormalizePhoneConvertsPersianDigits$' -count=1` |
| `docs/openapi_test.go` | `TestOpenAPITelegramLoginDocumentsPersianPhoneDigits` | Assert `phone_number` documentation mentions Persian-digit conversion. | PASS | `go test ./docs -run '^TestOpenAPITelegramLoginDocumentsPersianPhoneDigits$' -count=1` |

## F. Red-phase evidence

- Gateway command:
  `go test -overlay=/private/var/folders/bf/3vs5mcfd79b4gpgd0qxln7dw0000gn/T/opencode/login_phone_test_overlay.json ./internal/gateway -run '^TestLoginStartNormalizesPersianPhoneDigits$' -count=1`
- Gateway exit code: `1`.
- Gateway failure excerpt:
  ```
  login start calls=1 request={... Phone:+۹۸۹۱۲۳۴۵۶۷۸۹}; want phone +989123456789
  ```
- Account-auth command:
  `go test ./internal/accountauth -run '^TestPhoneLoginNormalizesPersianDigitsBeforeMTProto$' -count=1`
- Account-auth exit code: `1`; assertion reports the Persian-digit input was passed unchanged.
- Appconfig command:
  `go test ./internal/appconfig -run '^TestNormalizePhoneConvertsPersianDigits$' -count=1`
- Appconfig exit code: `1`; assertion reports digits remained Persian after existing separator removal.
- Why these are genuine Reds: each package compiled and executed the new behavior
  assertion; current production code leaves numerals unchanged.
- Environment/unrelated failures: the ordinary gateway test command cannot
  compile because pre-existing untracked `stats_hardware_expanded_test.go`
  refers to missing hardware API types. An overlay blanked only that unrelated
  test file; the new gateway assertion then ran and failed as intended.

## G. Implementation instructions

1. Verify authorization explicitly names this handoff before editing production
   code.
2. Read the mandatory implement workflow, this file, and the TDD/API
   documentation skills. Review current `git status` before touching any file.
3. Rerun the §F tests, using the same narrow gateway overlay if the unrelated
   hardware test still blocks compilation.
4. Implement §D in order. Keep one shared normalizer and preserve the existing
   format-stripping contract.
5. Update the OpenAPI description and its focused contract test; do not change
   route/schema shapes.
6. Record actual outcomes and deviations in §J and update `STATE.md`/`LOG.md`.

## H. Validation

- Targeted: the three tests in §E and focused OpenAPI contract test.
- Regression: `go test ./internal/appconfig ./internal/accountauth`; targeted
  gateway login/account tests, with narrow overlay if needed.
- Static: `gofmt`, `go vet ./...`, `go build ./...`, and `git diff --check`.
- Done when the acceptance criteria in §B pass and all commands/outcomes are
  accurately recorded in §I/§J.

## I. Progress

- [x] Discovery completed
- [x] Plan written
- [x] Tests written (§E)
- [x] Red verified (§F)
- [x] Approved by user
- [x] Implementation started
- [x] Targeted tests passed
- [ ] Regression tests passed
- [ ] Validation complete → status `DONE`

## J. Final notes

- User approved this handoff on 2026-11-28.
- Added a shared Persian-to-ASCII digit helper in `internal/phone` and reused it in config normalization,
  account-auth start, and the HTTP login-attempt handler. Config retains its
  existing separator stripping; API and service paths preserve other characters.
- Updated the OpenAPI request description and added a focused contract test.
- Targeted appconfig/accountauth tests, relevant gateway login/account tests
  (using a narrow overlay), the focused OpenAPI tests, `go build ./...`, scoped
  gofmt checks, and scoped `go vet` pass.
- Full `go test ./...` remains blocked/red by unrelated dirty-tree hardware API
  compile errors, workflow fixtures missing required names, OpenAPI local-channel
  and hardware-total contract mismatches, and gotd sticker readback. Full
  `go vet ./...` is blocked by the same missing hardware test APIs. Full docs
  tests fail the existing local-channel and hardware-total assertions.
- `git diff --check` reports existing trailing whitespace in unrelated
  `account-option.tsx` and `permissions-dialog.tsx`; scoped changed-file check is
  clean. Preserve all unrelated dirty/generated work.
