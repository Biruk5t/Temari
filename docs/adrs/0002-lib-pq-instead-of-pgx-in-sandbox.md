# ADR 0002: `lib/pq` used instead of `pgx/v5` for code built in this environment

**Status:** Accepted, environment-specific - reversible

## Decision
Code written and verified in this sandbox uses `github.com/lib/pq` as the
PostgreSQL driver via `database/sql`, not `github.com/jackc/pgx/v5` as
Technical Documentation §3.4/§11.5 specifies.

## Context
This sandbox's network egress allowlist does not include `proxy.golang.org`
or `sum.golang.org` (the normal Go module proxy). `GOPROXY=direct` (fetch
straight from GitHub via git, which *is* allowlisted here) works for simple
dependency graphs, but `pgx/v5`'s current release requires Go >= 1.23 (this
sandbox has Go 1.22 from Ubuntu's apt repo, and the Go toolchain
auto-upgrade mechanism itself needs `golang.org`, which is blocked). Older
pgx/v5 versions compatible with Go 1.22 pull in transitive test
dependencies that resolve through `gopkg.in`, also blocked, with no
practical GitHub-mirror workaround (each blocked host led to another one
deeper in the graph).

`lib/pq` has no such transitive chain and built cleanly on the first try.

## This is NOT necessarily a constraint on your own machine
A developer machine or CI runner with normal, unrestricted internet access
should be able to `go get github.com/jackc/pgx/v5` without any of this
friction. This ADR exists so a future session (in this sandbox or a
different one) understands *why* `lib/pq` appears in `go.mod` instead of
`pgx`, and doesn't waste time re-discovering the same network walls.

## Trade-off
`lib/pq` is stable and widely used, but is now effectively in maintenance
mode (no new features), and lacks some pgx-specific capabilities the
Technical Documentation assumes are available for later phases:
`pgxpool`'s more sophisticated connection pooling, native `LISTEN/NOTIFY`
ergonomics, and binary protocol performance advantages under high
concurrency (relevant to the "tuition deadline morning" burst scenario
§3.4 calls out).

The security property that matters most right now - parameterized queries
preventing SQL injection (§11.5 threat model) - is fully preserved:
`database/sql` prepared statements work identically regardless of driver.

## Recommendation
Switch to `pgx/v5` (with `pgxpool` for connection pooling) as soon as
development moves to an environment with normal network access - ideally
before Phase 5 (Finance & Payments), where pgx's stronger consistency and
concurrency guarantees matter most. The switch is contained to
`pkg/db/db.go` and the `_ "github.com/lib/pq"` import; no other code
depends on driver-specific behavior.
