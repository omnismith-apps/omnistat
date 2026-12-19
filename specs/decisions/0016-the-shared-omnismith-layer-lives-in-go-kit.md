---
status: accepted         # proposed | accepted | deprecated | superseded
date: 2026-12-19
deciders: [evgenii, Claude]
supersedes: null
---

# ADR-0016: The shared Omnismith layer lives in go-kit

## Context

omnistat and the application gpu-price-aggregator both need the same Omnismith code:
the SDK client with its retry transport and error mapping, the fake server for tests, the
additive schema reconciler, and the wait for read-after-write (`settle`). The second
application started as a copy of the code of omnistat. The two copies then diverged: the
client and the fake server of the second application are a superset, and it uses SDK
v1.0.20 while omnistat used v1.0.18. Third-party developers need the same code to write their
own Omnismith applications.

Constitution II requires that all communication with the API goes through the official SDK.
ADR-0003 requires that the core sees only an additive-only interface.

## Decision

The shared Omnismith layer moves to the public module `github.com/omnismith-apps/go-kit`:
the packages `omni`, `omni/omnitest`, `schema`, and `settle`. omnistat imports it and deletes
its own copies in `internal/omni`, `internal/schema`, and `internal/settle`.

omnistat keeps what is specific to it: the manifests and their resolution (`internal/manifest`),
the modules, the buffers, `publish`, and `identity`. The kinds of `internal/manifest` are
aliases of `schema.Kind`. `manifest.Desired.Schema()` converts the resolved schema for the
reconciler and sets the `Component` label of each attribute from its module. The narrow
interfaces `publish.API` and `identity.API` stay in their packages. Their types and sentinel
errors are aliases of the types and errors of `omni`, so that `*omni.Client` satisfies them.

The schema plan JSON, the schema apply logs, and the conflict text say "component" where
they said "module".

## Alternatives considered
- **Keep both copies.** The copies diverge again, and every fix needs two changes.
- **Share the code but keep it in omnistat.** A third-party developer must then import an
  application, and the release of omnistat would control the library.
- **A wrapper type in omnistat for each go-kit type.** It adds conversion code for no gain,
  because the types are identical.

## Consequences
- Positive: one implementation of the client, the fake server, and the reconciler. An SDK
  upgrade touches one module (this change moves omnistat from SDK v1.0.18 to v1.0.20).
- Positive: constitution II still holds. `go-kit` is the only code that imports the official SDK,
  and omnistat imports no SDK package. ADR-0003 still holds: `schema.API` has no destructive
  method, and package `omni` has no delete or replace operation.
- Negative / accepted trade-offs: a change to the shared layer needs a commit in go-kit, a tag,
  and a `go get` in omnistat. go-kit is v0, so its API can change in a minor version.
  The output of omnistat changes in one place: "component" replaces "module" in the schema plan
  JSON, the schema apply logs, and the conflict text.
- Follow-ups: when a new module or a change to the schema flow needs a new Omnismith operation,
  add it to go-kit first.
