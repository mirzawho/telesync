---
name: api-documentation
description: Keep the standalone OpenAPI contract synchronized with gateway routes.
---

# API documentation

Load this skill before changing an HTTP route, method, request/response type,
status, permission, limit, pagination rule, or its API documentation.

## Procedure

1. Change the code and behavior tests first; use the TDD skill for the test loop.
2. Verify the route, method, request/response types, statuses and authorization
   against the gateway handlers and their DTOs. Do not infer contracts from
   endpoint names or invent a route.
3. Update `docs/openapi.yaml`, which is the standalone source embedded by
   `docs/docs.go` and publicly served at `/docs/openapi.yaml`.
4. Keep authentication accurate: protected API routes use `BearerAuth`;
   `/healthz` and `POST /api/v1/auth/login` are public.
5. Run `go test ./docs ./internal/gateway -run 'OpenAPI|ScalarDocs' -count=1`
   and the relevant handler tests. Tests validate the YAML, component
   references, security, route parameters, public Scalar/spec endpoints, and
   authentication isolation.
6. The Scalar page is served at `/docs` and must continue to resolve its spec
   when mounted under `/admin`.

Never hand-edit generated pages: the OpenAPI YAML is intentionally maintained
as a single standalone contract, not generated from Go source.
