# Changelog

## v0.0.5

### Personal Telegram and Cat accounts

- Users can connect and manage their own Telegram/Cat accounts rather than
  sharing centrally authorized client sessions.
- Account-scoped API routes and panel flows cover login attempts, account
  lifecycle, channels, messages and account-owned background work.
- Telegram account sessions are sealed with AES-256-GCM using the configured
  session-encryption key.
- Workers, channel ownership, update state and automation work are scoped to
  the owning account. Event identity now includes the account, so one user's
  automation does not suppress another user's matching channel event.

### Upgrade notes

- The forward-only migration preserves existing records and channel row IDs.
- Existing shared sessions are quarantined without an owner; they are not
  automatically assigned to a user or started as workers.
- Configure and persist the account session-encryption key before users log in.
  Review [the v0.0.5 migration guide](docs/MIGRATION-V0.0.5.md) and back up the
  database and existing session data before upgrading.

The v0.0.4 channel explorer, asynchronous send/edit operations, native media
publishing, webhooks and workflows remain available; their original release
history is preserved in Git.
