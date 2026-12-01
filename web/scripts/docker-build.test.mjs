import assert from "node:assert/strict"
import { readFileSync } from "node:fs"
import test from "node:test"

const dockerfile = readFileSync(new URL("../../Dockerfile", import.meta.url), "utf8")
const compose = readFileSync(new URL("../../compose.yaml", import.meta.url), "utf8")
const dockerignore = readFileSync(new URL("../../.dockerignore", import.meta.url), "utf8")
const bootstrapConfig = JSON.parse(readFileSync(new URL("../../docs/telesync.empty.json", import.meta.url), "utf8"))

test("Go build exposes conservative, configurable memory and parallelism settings", () => {
  assert.match(dockerfile, /^ARG BUILD_GOGC=30$/m)
  assert.match(dockerfile, /^ARG BUILD_GOMAXPROCS=2$/m)
  assert.match(dockerfile, /^ARG BUILD_PARALLELISM=1$/m)
  assert.match(dockerfile, /GOGC=\$\{BUILD_GOGC\}/)
  assert.match(dockerfile, /GOMAXPROCS=\$\{BUILD_GOMAXPROCS\}/)
  assert.match(dockerfile, /go build[\s\S]*?-p \$\{BUILD_PARALLELISM\}/)
})

test("Go module and compiler caches persist across download and build steps", () => {
  const lineBreak = /(?:\\\r?\n|\s)+/
  assert.match(dockerfile, new RegExp(`RUN --mount=type=cache,target=/go/pkg/mod${lineBreak.source}go mod download`))
  assert.match(dockerfile, new RegExp(`RUN --mount=type=cache,target=/go/pkg/mod${lineBreak.source}--mount=type=cache,target=/root/.cache/go-build[\\s\\S]*?go build`))
})

test("frontend output is independent of Go source changes and npm uses a cache mount", () => {
  const panelBuild = dockerfile.indexOf("node web/scripts/build-panel.mjs")
  const goStage = dockerfile.indexOf("FROM golang:")
  assert.notEqual(panelBuild, -1)
  assert.ok(panelBuild < goStage, "panel should be built before the Go stage")
  assert.doesNotMatch(dockerfile.slice(0, goStage), /COPY \. \./)
  assert.match(dockerfile, /RUN --mount=type=cache,target=\/root\/\.npm\s*\\?\s*npm ci/)
  assert.match(dockerfile, /COPY web\/package\.json web\/package-lock\.json/)
  assert.match(dockerfile, /COPY --from=panel .*internal\/panel\/files/)
})

test("Compose forwards overridable Go build resource arguments", () => {
  for (const [name, value] of [
    ["BUILD_GOGC", "30"],
    ["BUILD_GOMAXPROCS", "2"],
    ["BUILD_PARALLELISM", "1"],
  ]) {
    assert.match(compose, new RegExp(`${name}: \\$\\{${name}:-${value}\\}`))
  }
})

test("Compose starts from the image's no-client config without requiring a host config file", () => {
  assert.match(compose, /TELESYNC_CONFIG: \/etc\/telesync\/telesync\.json/)
  assert.doesNotMatch(compose, /source: \.\/telesync\.json/)
  assert.match(dockerfile, /COPY docs\/telesync\.empty\.json \/etc\/telesync\/telesync\.json/)
  assert.match(compose, /path: \.env\s+required: false/)
  assert.deepEqual(bootstrapConfig.clients, [])
  assert.equal(bootstrapConfig.api.listen_addr, "0.0.0.0:8080")
  assert.equal(bootstrapConfig.api.allow_localhost_port, true)
  assert.match(compose, /ports:\s*\n\s+- "127\.0\.0\.1:8080:8080"/)
  assert.equal(bootstrapConfig.runtime.data_dir, "/data/db")
  assert.match(dockerfile, /COPY --from=build --chown=65532:65532 \/out\/data \/data/)
})

test("Build keeps the existing runtime image, non-root user and build-time stamping", () => {
  assert.match(dockerfile, /node web\/scripts\/version\.mjs --stamp "\$VERSION"/)
  assert.match(dockerfile, /FROM gcr\.io\/distroless\/static-debian12:nonroot/)
  assert.match(dockerfile, /USER nonroot:nonroot/)
  assert.match(dockerfile, /CGO_ENABLED=0\s*\\?\s*GOOS=linux/)
})

test("the Go binary receives the same version as the panel", () => {
  assert.match(dockerfile, /^ARG VERSION=""$/m)
  assert.match(dockerfile, /if \[ -n "\$VERSION" \]; then BUILD_VERSION="\$VERSION"; else BUILD_VERSION=development; fi/)
  assert.match(dockerfile, /-X main\.buildVersion=\$\{BUILD_VERSION\}/)
})

test("Docker context excludes host dependency trees without excluding lockfiles", () => {
  assert.match(dockerignore, /^web\/node_modules$/m)
  assert.match(dockerignore, /^web\/apps\/web\/node_modules$/m)
  assert.doesNotMatch(dockerignore, /^web\/package-lock\.json$/m)
})
