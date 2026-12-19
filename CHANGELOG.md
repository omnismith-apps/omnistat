# Changelog

All notable changes to this project are documented here.
Format: [Keep a Changelog](https://keepachangelog.com/en/1.1.0/); versioning: [SemVer](https://semver.org/).

## [Unreleased]

## [0.7.0] - 2026-12-19

omnistat uses the shared go-kit library for all Omnismith access.

### Changed
- The Omnismith client, the schema reconciler, and settle moved to the shared library
  [go-kit](https://github.com/omnismith-apps/go-kit) (ADR-0016). SDK 1.0.18 → 1.0.20.
- The schema plan JSON, the schema apply logs, and the conflict text say "component"
  instead of "module".

### Fixed
- `ups`: a hung apcupsd now always fails the collection with "deadline exceeded". Before, the
  reason was sometimes a bare "i/o timeout".
- Two tests that failed on some CI runs: the UPS run test on Windows, and the repeated
  collection failure test of the daemon.

## [0.6.0] - 2026-10-05

omnistat monitors a UPS, and every record it owns is identified by its platform key.

### Added
- The `ups` module (feature 012, ADR-0015), **off by default, Linux only**: a UPS read
  from apcupsd's Network Information Server (`modules.ups.address`, default
  `127.0.0.1:3551`), every 10s. The UPS becomes **its own record** on a new `ups`
  template, keyed by its serial number (or `modules.ups.identity`) and linked to the
  host by `ups_host`:
  - state for automations: on battery, battery low, replace battery, communication
    lost, overload, the time and reason of the last transfer to battery (which changes
    even for dips shorter than the poll), and the last self-test result;
  - identity: name, model, serial number, battery date;
  - metrics: battery charge, runtime left, load %, estimated load in watts, input,
    output and battery voltage, temperature, line frequency.

  Readings a UPS does not report are logged once. While apcupsd has lost the UPS, only
  the communication flag and the identity are published.
- Records other than the host (feature 011, ADR-0014): a module can own an *entity
  template*. Each record is created once, linked to the host by a reference that shows
  the hostname, and published with its own values. `run --dry-run` shows each record,
  and whether it would be created.
- Module settings: a module may accept keys of its own under `modules.<name>` (first
  used by `ups`). An unknown key is still an error.

### Changed
- **The host entity is found by its platform external key** (feature 011, ADR-0014),
  the identity omnistat always had, with no search and no wait. A first start creates
  it atomically, so two concurrent first starts can no longer create two host entities.
  Host entities created by 0.5.0 and earlier are **adopted** on the first start: found
  by `machine_id` once and given their key. A key someone else already set is never
  changed. `omnistat identity` says when a host would be adopted. `machine_id` is still
  published.
- A module that keeps failing for the same reason is logged once at warn, not on every
  collection. Repeats are counted in the daemon's publish summary, and the recovery is
  logged with the number of failures (amends spec 003 FR-010).
- The one-shot `run` exits with the partial status when a module's record could not be
  written.
- Omnismith Go SDK upgraded from v1.0.15 to v1.0.18.

## [0.5.0] - 2026-09-27

omnistat reports the network.

### Added
- The `net` module (feature 010): how much traffic the host moves, and whether its
  network stack is healthy. Fifteen metrics on the host entity, collected every 30s:
  - traffic of the **physical interfaces** only: receive and transmit throughput in
    Mbit/s (decimal), packets, errors and drops per second, each direction on its own.
    Loopback, bridges, veths, bonds, VLANs and tunnels are left out, so a container's
    traffic is counted once, on the NIC;
  - TCP: established connections, retransmitted share of segments sent, resets sent
    per second; on Linux also listen-queue drops per second and TIME_WAIT sockets;
  - UDP receive errors per second;
  - on Linux, the connection-tracking table's use against its limit.
  Linux and Windows. macOS collects no `net` value. A container with no physical
  interface, or a host without connection tracking, says so once in the log.
- Spec 010 (`net` module).

## [0.4.0] - 2026-09-26

omnistat upgrades itself.

### Added
- `omnistat upgrade` updates the installed service (feature 009, ADR-0013). It needs the
  same rights as install (`sudo` on Linux, an elevated prompt on Windows).
  - It finds the latest release, or the one given with `--version`. That can be a
    pre-release, or an older release to roll back to.
  - It downloads the archive for this host and verifies it against the release's
    `checksums.txt`, and checks that the new binary reports the expected version.
  - It then runs the new binary's own `service install`, which keeps the stored settings
    and the config.
  - `--check` only reports: exit 0 when up to date, 2 when an upgrade is available.
  - `--dry-run` shows what the new version's install would change.
  - Downloads use the proxy stored for the service when the environment sets none.
  - `OMNISTAT_RELEASES_URL` names an HTTPS mirror.
  - The download is unpacked next to the installed binary, never in `/tmp`, so hosts
    with a `noexec` `/tmp` work.
- Spec 009 (`omnistat upgrade`), ADR-0013 (what upgrade trusts).
- `make e2e-upgrade`: container acceptance of upgrade (Fedora 44, Debian 12, Rocky 8).

## [0.3.0] - 2026-09-26

omnistat reports disk space and disk I/O.

### Added
- The `disk` module (feature 008), on by default and collected every 30s:
  - **System volume**: `disk_root_used_pct` (as `df` computes it, so the root reserve counts as neither used nor available), `disk_root_available_gib`, and `disk_root_total_gib` (GiB, rounded down to two decimals). On Linux also `disk_root_inodes_used_pct`. The system volume is `/` on Linux, the drive holding Windows on Windows, and the data volume on macOS.
  - **Physical-disk I/O**: `disk_read_mibps`, `disk_write_mibps`, `disk_read_iops` and `disk_write_iops`, and on Linux `disk_busy_pct` (the busiest disk). Each I/O is counted once, on whole disks: partitions, LVM, RAID and loop devices are not added on top. Windows counts per lettered volume.
  - A one-shot `omnistat run` publishes real rates, measured over a short window.
  - On a filesystem with no inode limit (btrfs), inode usage is not published, and a notice is logged once.
- Spec 008 (the `disk` module).

### Fixed
- What a module logs (omission records, notices, debug records) now goes through omnistat's configured logger. It used to go to Go's default logger, which ignored `log.level` and `log.format`, dropped debug records, and bypassed the journal's priorities and the Windows Event Log (spec 003 FR-026 amended).

## [0.2.0] - 2026-09-25

omnistat installs itself as a systemd service on Linux.

### Added
- `omnistat service install|uninstall` on Linux with systemd 239 or later (feature 007, ADR-0012). `sudo omnistat service install`:
  - copies the binary to `/usr/local/bin/omnistat`;
  - creates `/etc/omnistat` with a commented starter `omnistat.yaml`;
  - stores the token and settings in `/etc/omnistat/omnistat.env`, readable by root only (lower-case proxy variables included);
  - writes, enables and starts `/etc/systemd/system/omnistat.service`.

  The service runs as a systemd dynamic user with no capabilities and a read-only, sandboxed view of the system (`systemd-analyze security`: 1.1 "OK"). It starts once the network is online and restarts one minute after any failure. Install checks the token, project and identity first; running it again upgrades the binary and unit and keeps settings, config and drop-ins. `--replace-token` and `--dry-run` (which shows the full unit) work as on Windows; uninstall keeps `/etc/omnistat` and your drop-ins.
- Under systemd, `run --daemon` reports readiness (`Type=notify`), so a start with a bad token fails visibly. On stop it extends systemd's stop timeout to cover its final publish. Log records reach the journal at their priority (`journalctl -u omnistat -p warning` shows only problems).
- On Linux and Windows, `service install` writes a commented starter config file when none exists, and asks for a project id that is set nowhere (spec 006 amended).
- `make e2e-systemd`: container acceptance of the systemd service on Fedora, Debian, Ubuntu and Rocky Linux, against a real API.
- Spec 007 (omnistat as a systemd service); ADR-0012 (the Linux service's security model).

### Changed
- `omnistat service` on macOS now says the service commands support Windows and Linux with systemd. The help text no longer marks them Windows-only.
- `make build` builds CGO-free, as the release does. It used to link the host's glibc dynamically, so a local build failed on older distributions such as RHEL 8.

## [0.1.0] - 2026-09-25

First release: Linux, macOS and Windows (amd64, arm64).

### Added
- omnistat runs on Windows (feature 006, ADR-0010). The host identity comes from Windows' machine GUID, derived like the other sources (`windows-machine-guid`).
- `omnistat service install` (Windows) installs omnistat as a service:
  - copies the binary to `Program Files`;
  - runs it as `NT SERVICE\omnistat` with a delayed automatic start and a restart one minute after any failure;
  - stores the token and settings as the service's environment, readable only by Administrators and SYSTEM, with the token asked for without echo;
  - checks the token, project and identity before changing anything.

  Running it again upgrades the service; `--replace-token` rotates the token, and `--dry-run` shows every change. `omnistat service uninstall` removes it all except the config directory (ADR-0011).
- As a service, omnistat logs to the Windows Application log (source `omnistat`) and reads `%ProgramData%\omnistat\omnistat.yaml`. A stop, shutdown or preshutdown request publishes what is buffered, as SIGTERM does.
- CI runs the unit tests on Windows, and `make lint`/`make crosscheck` also check the Windows build.
- Spec 006 (omnistat on Windows); ADR-0010 (Windows is a supported platform; constitution 1.1.0); ADR-0011 (the Windows service's security model).
- Release pipeline: pushing a `vX.Y.Z` tag publishes a GitHub Release with static binaries for linux, darwin and windows on amd64 and arm64 (`tar.gz`, `zip` on Windows), plus `checksums.txt`. The tag's CHANGELOG section becomes the release notes. GoReleaser (`.goreleaser.yaml`) and `.github/workflows/release.yml`; `make release-snapshot` and `make release-check` run it locally.
- `memory` module: `mem_used_pct` and `mem_available_mib` as metrics and `mem_total_mib` as a dimension, collected every 30s by default (feature 005). "Available" is the OS's own estimate of memory usable without swapping; amounts are whole MiB. macOS publishes only the total, because it maintains no available-memory estimate.
- Spec 005 (`memory` module); ADR-0009 (host readings live in one core package).
- `cpu` module — omnistat's first metric provider: `cpu_usage_pct` and the `load_avg_1/5/15` averages as metrics, `cpu_model`, `cpu_cores` and `cpu_arch` as dimensions, collected every 10s by default (feature 004).
- Per-attribute platform support in manifests: an attribute declares where it can be collected, is skipped elsewhere with one startup message, and is declared in the schema everywhere so a mixed fleet converges on one schema (ADR-0007). Load averages are not collected on Windows, which maintains none.
- Rate providers may keep the previous counter reading and prime themselves on the first call, so a one-shot `omnistat run` publishes a real CPU measurement rather than nothing (ADR-0006).
- `make crosscheck`: the binary must build `CGO_ENABLED=0` for linux, darwin and windows on amd64 and arm64.
- Spec 004 (`cpu` module); ADR-0006, ADR-0007, ADR-0008.

### Fixed
- `omnistat run --dry-run` on a project whose schema is not applied yet no longer reports `observation dropped` for a list value such as `cpu_arch`. A value whose option the shown plan would create is printed with `(option created by schema apply)`, or `"pending_option": true` in JSON. An option neither present nor planned is still an error (spec 003 FR-021, amended).
- SDK bumped to `github.com/omnismith-sdk/go v1.0.15`. `GetEntityChart`'s `start`/`end` are now `int64`, so `EntityChart` no longer rejects times past January 2038.
- Host-entity resolution no longer creates a duplicate when resolving right after a create. The platform processes writes asynchronously, so a new entity is briefly unsearchable. The re-search after a create now waits (bounded, about 3s) until it can see the entity it created, and then runs its concurrent-creation check (spec 002 FR-012, amended).
- Schema reconciliation tolerates discovery lagging behind its own writes. List item ids are taken from the create response. Ids learned from writes are never dropped by a stale read. Objects this run created are not created again. A fleet-race re-read waits for the object before declaring it absent (spec 001 FR-024/FR-025, amended).
- `cpu_usage_pct` and `mem_used_pct` are published rounded to two decimal places instead of full float precision (spec 004 FR-005, spec 005 FR-007, amended).
- `modules.<name>.enabled: false` failed with `config: override for unknown module "<name>"` for every module. A config block carrying only `enabled` or `interval` was recorded as a schema override and then resolved against the manifests the switch had just removed; switches are no longer treated as overrides (spec 001 FR-006, US-4/1).

### Changed
- In daemon mode, successful publishes are logged at `debug`. At `info` the daemon logs the first publish, `publish recovered` after failures, and a `publish summary` every `log.summary_interval` (default `15m`; `0` restores one info line per publish). The summary gives publishes, dimensions, observations, requests, dropped, failed and the longest duration. Failures and drops are still logged when they happen, and one-shot runs are unchanged. As a Windows service this cuts the Application log from ~1 440 to ~100 omnistat events a day (spec 003 FR-026a).
- Host readings for every value module now come from one core package, `internal/hostread`, the only importer of gopsutil; `cpu` moved onto it with no change in behaviour (ADR-0009). The one-record-per-collection omission report is shared as `module.Omissions`.
- New dependency: `github.com/shirou/gopsutil/v4` supplies host readings for value modules, behind a narrow per-module interface (ADR-0008).

- `omnistat run [--daemon] [--dry-run [--json]]`: reconcile → resolve the host entity → collect every module → publish; one-shot by default (exit 2 when a module failed), daemon mode with per-module collection intervals (`modules.<name>.interval`) and a publish interval (`publish.interval`), collection-time stamps, bounded in-memory buffering through outages, final flush on SIGTERM/SIGINT (feature 003).
- `hostname` module: the host entity's human-readable label (feature 003).
- Provider contract for value modules (`module.Provider`); ADR-0005 (the core owns the clock).
- Spec 003 (run loop, publisher & `hostname` module).
- `machine-id` module and `omnistat identity [--json]`: stable derived host identity (HMAC-SHA256 of the OS machine id, ADR-0004), static override via `identity.static` / `OMNISTAT_IDENTITY`, idempotent host-entity resolution (feature 002).
- `make sandbox`: build-tagged tests against a real project.
- `omnistat schema plan|apply|verify`: module manifests, YAML config with slug/template overrides, additive schema reconciliation with dry-run, conflict detection, fleet-race handling and JSON plan output (feature 001).
- ADR-0002 (attribute-side binding), ADR-0003 (additive-only API interface).
- Clear guidance when the token has no access to the configured project (`project_access_denied`).
- Specs 001 (module manifests & schema reconciliation) and 002 (`machine-id` & host identity) — approved.
- ADR-0001: modular, schema-owning exporter (not blueprint-bound); constitution v1.0.0 ratified.
- Project scaffold: spec-driven layout (`specs/`), constitution skeleton (modular,
  schema-agnostic exporter), templates, agent manual (`AGENTS.md`), CI gate, `omnistat version` stub.
