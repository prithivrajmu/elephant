# Changelog

All notable changes to this project are documented here. The format is based on
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/). Elephant is in
pre-1.0 development; compatibility is not yet guaranteed. Versions from 0.9.1 use a
regular release tag; earlier releases used `-beta` or `-pilot` suffixes.

## [Unreleased]

## [0.16.0]

Full notes in [docs/releases/v0.16.0.md](docs/releases/v0.16.0.md).

### Added

- Report recall attempts, hits, empty requests, sources and omissions separately from explicit lesson outcomes. Support task-bound feedback during automatic review.
- Set the hook result limit with `elephant init --limit` and adjust the maximum count in Memory Palace.
- Show idle sessions and sessions outside their configured project in the macOS menu.

### Changed

- Filter weak matches on routine words when a stronger match exists. Remove the suggested three-lesson cap from automatic review.
- Use Go 1.27.5 for release builds and update the hosted Hono dependencies.

## [0.15.3]

Full notes: [docs/releases/v0.15.3.md](docs/releases/v0.15.3.md).

### Changed

- The macOS menu-bar **Updates** menu now updates Elephant as one product. One
  confirmation installs into every Elephant binary in use: connected server
  executables, the companion, and each process's `elephant` on `PATH`. The
  same file counts once; npm launcher cache copies are listed but not replaced.
  Each binary uses its own version and release lane, so one install can target
  different releases. Failures are reported per binary.
- Disable checks for the whole menu when the companion, any connected session, or
  any connected store disables them. An enabled store cannot override a disabled
  store, and the menu does not write the combined decision to store files. The CLI
  and Memory Palace remain per store. Session GitHub tokens are ignored; private
  repositories require the token in the process that started the menu bar.
- List every distinct running companion and engine version in the menu's top row.
  Show **Restart Needed** whenever a connected process differs from its executable
  on disk, including replacements made outside this menu. Nothing restarts
  automatically; replacing the companion requires **Hide Menu Bar** before the new
  code runs.

## [0.15.2]

Full notes: [docs/releases/v0.15.2.md](docs/releases/v0.15.2.md).

### Fixed

- Remove generator marks from the full light and dark Elephant logo artwork while
  preserving the supplied image content. The other five logo assets are unchanged.

## [0.15.1]

Full notes: [docs/releases/v0.15.1.md](docs/releases/v0.15.1.md).

### Changed

- Use the supplied Elephant artwork for the dashboard, browser icon, README
  (light/dark variants), and native dialogs. Keep the menu-bar silhouette unchanged.

## [0.15.0]

Full notes: [docs/releases/v0.15.0.md](docs/releases/v0.15.0.md).

### Added

- A native macOS elephant menu-bar icon shared by active MCP and Memory Palace
  processes. Open a secure local dashboard or hide the icon without stopping an
  agent session. Set `ELEPHANT_MENU_BAR=0` to disable it; other platforms are unchanged.
- Project-grouped native Sessions with MCP client identity, short instance IDs,
  exact-context dashboards, temporary nicknames, and metadata-only activity.
- Native update checks and explicitly confirmed checksum-verified installation,
  with installed/running-version distinction and no automatic restarts.
- Dreaming status, setup/configuration, consented Dream Now, schedule pause/resume,
  cancellation, and real last-result reporting. Manual requests keep foreground,
  daily-budget, concurrency, and commit guards; status reads are read-only.
- Scoped project-hook controls and local health checks with allowlisted redacted
  clipboard diagnostics. Explicit MCP calls continue while hooks are paused.
- A shared elephant logo for native dialogs and the README, included with release
  documentation assets.

### Security

- Build releases with Go 1.27.4 to fix the reachable `net/http` vulnerability
  GO-2026-6859. Keep the Go 1.26.0 compatibility floor.

## [0.14.0]

Full notes: [docs/releases/v0.14.0.md](docs/releases/v0.14.0.md).

- Add read-only `dream-eval` candidate-view retrieval probes and an optional local
  scheduler `--probe-file` gate. Failed/missing probes leave affected inputs intact
  and record `eval_failed`; real usefulness feedback remains separate.
- Add opt-in `--review-order risk` within bounded ID pages, preserving pagination
  coverage and byte budgets while reviewing negative-feedback memories first.
- Add six offline source-backed fixture controls, CI execution, a trusted external
  reviewer mode, and an opt-in real Codex adapter smoke test. Fixture scores do not
  establish model quality or downstream coding improvement.

## [0.13.0]

Full notes: [docs/releases/v0.13.0.md](docs/releases/v0.13.0.md).

### Fixed

- The command reviewer now enforces its 256 KiB stdout limit during subprocess
  copying. An inherited buffer method previously bypassed the bounded writer.
- Idle reviewer output must match the JSON contract exactly. Duplicate keys,
  case-mismatched fields, nulls and malformed results are rejected and reported
  as `invalid_output`, without retaining raw diagnostics.
- Dreaming reports oversized memories in a bounded skip list and continues the
  queue. Idle status keeps their IDs and byte requirements. Pages containing only
  skipped memories advance without launching a reviewer.
- Idle dreaming validates all proposals before the first save, including disjoint
  inputs, scope, source checks, sensitive content and writing policy. A malformed
  later proposal no longer leaves an earlier replacement saved.

### Added

- Dream schedule status explains eligibility with `ready`, `wait_reason`, and
  `next_eligible_at` when only timing gates remain. The estimate accounts for
  idle delay, cooldown and the UTC daily cap. The dreaming guide covers status
  troubleshooting and further improvements with explicit evidence requirements.
- Opt-in automatic idle dreaming through existing hooks: a single leased watcher,
  persisted activity/session tracking, quiet period, cooldown, daily run cap,
  reviewer timeout and cancellation on resumed work. A read-only Codex adapter
  and a trusted command protocol return proposals; Elephant alone commits them
  after rechecking activity and source revisions. Inspect or pause through
  `dream-schedule`; reinitialization preserves settings.

- Host-driven dreaming: bounded private-memory review, source-check provenance,
  and atomic corrections or consolidation through `dream_memory`/`commit_dream`.
  CLI commands `dream` and `dream-commit`, plus the `memory_dream` prompt, expose
  the same workflow. Input revisions and applicability conditions are checked
  before retirement. Interactive passes use the connected agent; no pass infers
  helpful feedback from generated notes.

## [0.12.0]

Full notes: [docs/releases/v0.12.0.md](docs/releases/v0.12.0.md).

### Added

- Hooks print a one-line status the user can see (`systemMessage`): how many
  lessons were recalled on each prompt, and when an end-of-task review starts.
  Hook context stays invisible to the user, so Elephant looked inactive.
- Offline memory-tax evaluation experiments: explicit synthetic/sanitized fixtures,
  a store-free helper for the actual recall engine, raw BM25 and optional local
  dense/reranked baselines, combined retrieval ablations, bounded follow-up QA
  adapters, and span-aware retrieval diagnostics. This does not enable transcript
  collection or change production recall. See `experiments/memory_tax/README.md`.

## [0.11.0]

Full notes: [docs/releases/v0.11.0.md](docs/releases/v0.11.0.md).

### Changed

- Recall injects fewer unrelated lessons. A memory that shares only generic terms
  with the task, such as `py`, `run`, `test` or `fix`, is no longer admitted. Simple
  plurals now match (`models` and `model`). In a 14-memory, 8-task fixture, unrelated
  injections fell from 43 to 8 with no needed lesson lost, and tasks with nothing
  relevant in memory now get none. Local recall only; the hosted Cloudflare worker
  is unchanged.
- Recall scores lessons with TF-IDF cosine, the measure the near-duplicate check
  already uses, and admits only lessons at or above 0.074. BM25 and the
  generic-term gate are gone. On 78 labelled tasks over a real store, recall
  injected 161 lessons instead of 265, more of them useful (52 vs 48) and far
  fewer unhelpful (65 vs 158); 6 of 20 off-topic tasks now get nothing. The
  relevance fixture's unrelated injections fell from 8 to 4. Local recall only.
- The dashboard's tokens baseline counts only memories that recall can admit.

### Fixed

- A lesson that Elephant refuses on purpose (near-duplicate, writing check,
  sensitive content or invalid fields) no longer makes the task status read
  `capture failed`. It is journalled as `capture_rejected` with a reason code.
  A save after a refusal reads `saved 1 lesson`. Refusals with no save read
  `saved 0 lessons · 1 attempt rejected`. A store or input error still reads
  `capture failed`. `task-status --json` adds a `rejected` count.

## [0.10.0]

Full notes: [docs/releases/v0.10.0.md](docs/releases/v0.10.0.md).

### Changed

- `record_memory` and `remember` refuse a lesson that is similar to one you can
  already recall here, including your personal lessons, and list up to three of them.
  Before, only a byte-identical lesson in the same scope was caught. Resend with
  `supersedes` to retire the listed lessons in the same save, or with `distinct_from`
  to save a different lesson. In a replay of 159 real saves, the check caught 72% of
  repeated or updated lessons; 9% of saves were refused with no duplicate listed.

### Security

- Release builds use Go 1.27.3. It fixes GO-2026-6809 in `crypto/x509`, which
  `govulncheck` reports against Go 1.27.2.

## [0.9.2]

Full notes: [docs/releases/v0.9.2.md](docs/releases/v0.9.2.md).

### Fixed

- A review that a new prompt interrupts now saves its lessons under its own task.
  Before, `remember` and `task-status` failed with "task changed before capture"
  and the lesson was lost.
- A stale `task-status` command now prints a read-only line instead of failing.
  The new states are `superseded` and `already_reported`.
- When a hook fails, Claude Code now shows the error text. Before, it showed only
  "See hook stderr for details".
- Dashboard and `stats` no longer present "context tokens avoided" as a saving. The
  figure compares against loading every memory, not against using no memory.

### Security

- Release builds use Go 1.27.2. It fixes nine standard-library vulnerabilities that
  `govulncheck` reports against Go 1.27.1 in `net/http`, `crypto/tls` and
  `net/textproto`, which Elephant's cloud sync and dashboard use.

### Added

- Local recall phase traces, p50/p75/p95 Memory Palace metrics, deterministic
  performance ratchets, and synthetic setup/recall/capture/Palace journey reports.
- A scheduled performance workflow that publishes scale evidence without using
  noisy wall-clock timing as a pull-request gate.
- `doctor` reports agent guidance that is older than the installed version, with
  the command that updates it.
- Releases publish when a `vX.Y.Z` tag is pushed, not on every merge to `main`.

### Changed

- Recall receipts now retain local profile, store-open, candidate-load and
  rank/render timings plus bounded work counts. Task text remains excluded.
- Unreviewed edits and failed tool calls carry to the next task when the host
  skips the finish hook, for example after a user interrupt. The next finish hook
  then requests the review.
- Refusals from `remember` and `task-status` say what happened and what to do.
- The guidance text now tells the agent to report `capture status unavailable`
  with the error in one sentence. Run `elephant init` again to update it.
- `saved 1 lesson` is no longer written as `saved 1 lessons` after a capture failure.

## [0.9.1]

Full notes: [docs/releases/v0.9.1.md](docs/releases/v0.9.1.md).

### Fixed

- Plain `elephant update` checks published releases immediately instead of reading
  a cached result that can predate a new release.
- Repeated explicit checks show the available version and release link, even
  after a background hook has already announced the release.
- Cached JSON reads and update preferences remain offline unless `--check` is set.

## [0.9.0-beta]

Full notes: [docs/releases/v0.9.0-beta.md](docs/releases/v0.9.0-beta.md).

### Changed

- Faster local recall with cached word comparisons, early budget filtering, and
  indexed alternative-advice metadata. Ranking and applicability rules are preserved.
- Memory saves query matching evidence within the owner's scope instead of decoding
  the entire store. Equivalent label sets no longer create duplicate retry records.
- Memory Palace now includes the interactive brain atlas merged in PR #30.

### Added

- `setup --auto` installs project hooks and runs local diagnostics.
- `doctor` checks the configured binary, hooks, and agent guidance.
- The Memory Palace validation script now runs in release CI.

### Fixed

- Setup reruns preserve the selected agent and check store access before installing hooks.
- Repeated MCP file setup fills missing files without replacing edited content.
- Wizard project defaults follow a changed root, and failed file generation leaves
  the store's writing policy unchanged.

## [0.8.0-beta]

Full notes: [docs/releases/v0.8.0-beta.md](docs/releases/v0.8.0-beta.md).

First closed beta with public distribution, credential-format screening,
third-party notices, beta-channel updates, cloud-sync retirement protection,
and a checksum-verified npm launcher with pi/omp integration.

## [0.7.0-pilot]

Full notes: [docs/releases/v0.7.0-pilot.md](docs/releases/v0.7.0-pilot.md).

### Added

- Optional Cloudflare MCP service (authenticated, user-scoped Durable Objects)
  with all six memory tools available remotely.
- Explicit cloud sync with selected scopes, persistent offline outbox, stable
  retry IDs, revision conflicts and retirement propagation. No automatic upload.
- Reviewed team sharing: immutable proposals, separate reviewers, provenance,
  withdrawal and local approval before imported advice becomes active.
- `read_evidence` tool for allowlisted, read-only external MCP tools; evidence is
  untrusted and never automatically recorded.
- Backend contracts separating service operations from concrete local storage,
  with shared Go/TypeScript behavior fixtures.

### Changed

- Scoped SQL recall selects applicable candidates through SQLite indexes before
  decoding (synthetic 10,000-row selection: 87.9 ms to 4.8 ms).
- Update checks show progress and actionable messages for access, credentials,
  rate limits, connectivity and timeouts; releases are never installed
  automatically.

### Known limitations

- Packages are unsigned; ARM archives are cross-compiled.
- No hosted deployment or production load certification accompanies this release.

## [0.6.0-pilot]

Full notes: [docs/releases/v0.6.0-pilot.md](docs/releases/v0.6.0-pilot.md).

### Added

- Durable SQLite storage (WAL, FULL synchronization) with automatic JSONL
  migration that retains the original as `<store>.jsonl-backup`.
- `elephant backup` and `elephant restore` for consistent snapshots and verified
  recovery.
- Factual end-of-task status lines and cached, user-controlled release
  notifications.
- Six portable macOS/Linux/Windows archives with SHA-256 checksums.

### Fixed

- Windows drive-letter SQLite URIs.

### Known limitations

- Older binaries cannot read a migrated store.
- Memories and backups are not encrypted by Elephant.

[Unreleased]: https://github.com/prithivrajmu/elephant/compare/v0.13.0...HEAD
[0.13.0]: https://github.com/prithivrajmu/elephant/compare/v0.12.0...v0.13.0
[0.12.0]: https://github.com/prithivrajmu/elephant/compare/v0.11.0...v0.12.0
[0.11.0]: https://github.com/prithivrajmu/elephant/compare/v0.10.0...v0.11.0
[0.10.0]: https://github.com/prithivrajmu/elephant/compare/v0.9.2...v0.10.0
[0.9.2]: https://github.com/prithivrajmu/elephant/compare/v0.9.1...v0.9.2
[0.9.1]: https://github.com/prithivrajmu/elephant/compare/v0.9.0-beta...v0.9.1
[0.9.0-beta]: https://github.com/prithivrajmu/elephant/compare/v0.8.0-beta...v0.9.0-beta
[0.8.0-beta]: https://github.com/prithivrajmu/elephant/compare/v0.7.0-pilot...v0.8.0-beta
[0.7.0-pilot]: https://github.com/prithivrajmu/elephant/compare/v0.6.0-pilot...v0.7.0-pilot
[0.6.0-pilot]: https://github.com/prithivrajmu/elephant/releases/tag/v0.6.0-pilot

