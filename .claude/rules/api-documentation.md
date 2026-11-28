---
paths:
  - "internal/gateway/**"
  - "internal/rpc/**"
  - "docs/openapi.yaml"
---

# API contract and docs

When a route, method, request/response field, status, permission, limit, or
pagination rule changes, update `docs/openapi.yaml` from verified handler and
DTO behavior. The YAML is the maintained source, embedded by `docs/docs.go`,
and served with Scalar at `/docs`. Run the OpenAPI and gateway docs tests; do
not invent routes or inferred contracts.

Every resource route must apply `gateway.visible()` (deny by default, explicit
deny wins, writes require view). Resolve Telegram peer ids to local ids before
permission checks. Read routes must not write or publish.
