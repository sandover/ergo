# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Changed

- Building Ergo from source now requires Go 1.27. Event payload replay uses
  Go JSON v2; Ergo-written backlogs and released compatibility fixtures remain
  readable. The backlog and journal formats do not change. macOS binaries
  now require macOS 13 Ventura or later.
- Warm reads use a smaller binary replay cache, reducing CLI time and peak memory
  on large backlogs. Ergo rebuilds the disposable cache automatically; backlog
  and journal files require no migration.
- Full backlog reads decode each transaction header once, reducing first-use
  latency without changing JSONL records or recovery behavior.
- Compacted backlog reads decode each snapshot record once while keeping
  record-order validation and the existing snapshot format.

## [6.0.7] - 2026-11-18

### Fixed

- Interrupted writes recover safely when the backlog contains blank lines.
  Ergo can read transactions at the 10 MiB write limit.
- `sequence` and `move` reject new dependency cycles through epic membership.
  A move cannot promote a task that already has a recorded result.
- Renaming a legacy task preserves its body. Body writes reject invalid UTF-8
  before saving.
- Relative `--dir` paths find ancestor backlogs and produce absolute result
  links. `ergo info` reports the selected backlog file, including legacy names.
- A finished epic with a canceled child reports `canceled` when no child failed.

Ergo rebuilds its local replay cache as needed. Backlogs and journals require
no migration.

## [6.0.6] - 2026-11-05

### Fixed

- Homebrew casks now use current install steps to remove macOS quarantine from
  the Ergo binary without a deprecation warning.
- The VS Code extension now gives clearer recovery guidance when the Ergo CLI
  cannot run on Windows.

### Changed

- Task mutation code now uses focused builders while keeping command behavior
  and stored data unchanged.
- The planning skill, quickstart, and README now give shorter guidance. The
  quickstart also explains how to coordinate a backlog across Git worktrees.

## [6.0.5] - 2026-09-23

### Added

- `ergo list --json` now includes the unfinished effective dependency IDs in a
  `waiting_on` field for todo tasks that are not ready. Existing fields and
  human-readable list output remain unchanged.
- Windows contributors now have one documented validation command that covers
  the native CLI, PowerShell workflows, and the VS Code extension.

### Changed

- Windows log compaction now replaces files through the native write-through
  rename operation. Readers continue to see either the old complete log or the
  new complete log during replacement.
- Windows installation guidance now leads with WinGet and keeps the release
  archive as a clear fallback while the community package completes review.

### Fixed

- Windows cache boundaries now preserve CRLF backlogs instead of treating the
  carriage return as event data.
- Release checks now catch stale README installation links and reject a version
  whose major number disagrees with the Go module path before publishing.

## [6.0.4] - 2026-09-13

### Changed

- Common commands on the 30,380-transaction reference backlog now take about
  49-71 ms after the automatic cache is created, down from 72-98 ms in 6.0.3
  and roughly one second before caching.
- Full replay now reuses dependency-checking memory. First use and cache
  recovery allocate about 22% less temporary memory on the reference backlog.
- `ergo list` reads only task and dependency state because list output does not
  use journal history. Human and JSON list output remain unchanged.

### Compatibility

- Ergo rebuilds its disposable cache in the new single-document format
  automatically. Backlogs, journals, commands, and output formats do not
  change, and deleting `.ergo/cache.json` still restores full replay.

## [6.0.3] - 2026-09-09

### Fixed

- Large append-only backlogs now build and refresh an automatic disposable
  replay cache. On the 30,380-transaction reference fixture, warm commands take
  about 72-98 ms instead of roughly one second while preserving the complete
  authoritative history.
- Cache absence, corruption, replacement failure, or an unreadable cache falls
  back to full replay without changing command output or exit status. The cache
  is safe to delete and adds no command, flag, setting, or maintenance step.
- Ergo keeps `cache.json` and its temporary files out of Git through local
  `.ergo/.gitignore` rules without invoking Git or changing its index.

## [6.0.2] - 2026-09-09

### Fixed

- The Go module now uses the required `/v6` major-version suffix. After the
  next release, `go install github.com/sandover/ergo/v6/cmd/ergo@latest` will
  resolve the current Ergo 6 release.

### Compatibility

- Go-based installers and integrations must use the `/v6` import path for Ergo
  6. The older `/v4` path remains pinned to the final Ergo 4 release.

## [6.0.1] - 2026-08-24

### Fixed

- Read commands now share the repository lock, so independent list, show, and
  prune-preview operations can run concurrently. Writes remain exclusive,
  snapshots remain coherent, and the existing bounded lock wait is unchanged.
- `ergo init` now honors a global `--dir` target. An explicit positional
  directory takes precedence, and `--dir` accepts either a project or its
  `.ergo` directory.

## [6.0.0] - 2026-08-21

### Added

- Draft staging lets planners create visible task graphs that agents cannot
  claim before placement, dependency, and body setup finish. Use
  `ergo new task --draft` or `ergo new epic --draft`; draft work appears as `◌`.
- `ergo open <id>` provides the explicit handoff from staged planning to
  claimable work.

### Changed

- `ergo open <id>` moves draft, doing, or blocked work to unclaimed `todo`.
  Opening `todo` is an idempotent no-op. Open each leaf after graph construction
  finishes, then let ordinary dependency readiness control claims.
- `ergo list` stays focused on state, ownership, blockers, and readiness. Result
  evidence remains in the shared journal and the `ergo show <id>` projection.
- Human-readable list content caps at 120 columns on ultrawide terminals while
  preserving the physical width of narrower terminals.

### Removed

- **Breaking:** remove `ergo release`. Migrate `release` to `open`; migrate a
  blocked direct claim to `open` followed by `claim`. Finished work still
  retries through a specific claim, and historical release journal entries
  remain readable.
- Older Ergo binaries cannot read a backlog after the first draft record.
  Upgrade the CLI used by every agent before enabling staged creation.

### Upgrade from v5

| V5 intent | V6 command |
| --- | --- |
| Create work that needs several setup commands | `ergo new task <title> --draft` or `ergo new epic <title> --file <path> --draft` |
| Make staged work claimable | `ergo open <id>` after placement and dependency setup |
| Return doing or blocked work to todo | `ergo open <id>` |
| Resume finished work | `ergo claim <id> --agent <identity>` |
| Return a blocked task before retrying | `ergo open <id>`, then `ergo claim <id> --agent <identity>` |

### Compatibility

- Existing v5 backlogs remain readable, including historical `release` journal
  entries and legacy `error` or claimed-blocked states.
- New draft records require Ergo 6.0.0 or later. Upgrade every agent's CLI
  before enabling staged creation in a shared repository.
- The terminal, JSON listing, `show`, and Ergo Backlog extension use one
  interpretation of draft, readiness, lifecycle, and derived epic state.

## [5.0.3] - 2026-08-21

### Changed

- Common backlog operations now avoid redundant file reads and graph copies.
  Listing a 1,000-task backlog is more than twice as fast in the repository
  benchmark, while storage and command behavior remain unchanged.

## [5.0.2] - 2026-08-21

### Changed

- Human-readable list output now puts task IDs in a stable left column, making
  them easier to scan and copy while preserving the existing tree structure.

## [5.0.1] - 2026-08-21

### Fixed

- `ergo show <epic>` now nests headings from each child task body beneath the
  generated task heading. Standalone task output and `show <id> --body` remain
  unchanged.

## [5.0.0] - 2026-08-21

### Added

- Every repository now has one shared `.ergo/journal.jsonl` for all task work
  history and results. Creation and meaningful lifecycle calls write terse
  automatic entries; `ergo result <id> "<text>" [--file <path>]` records
  unlimited explicit results without changing task state.
- `ergo fail <id>` records work that finished without satisfying its objective.
  Failed tasks release dependencies, remain visible as unsuccessful outcomes,
  and can be claimed again for a retry.
- When every task in an epic has finished, the epic now completes even if some
  tasks failed. If at least one failed, the epic appears failed too, but it
  still releases tasks that depend on it. A blocked task still prevents the
  epic from completing. The terminal, `ergo list --json`, and the VS Code
  backlog show the same result. Epic state remains calculated from its tasks;
  Ergo does not store a second copy.

### Changed

- Lifecycle `-m` text now belongs to the command's journal entry. Result files
  use `ergo result --file`; lifecycle `--result` now returns clean-cutover
  guidance.
- When the backlog is compacted, the journal is compacted too. Ergo migrates
  legacy messages and results once, preserves every explicit result, and
  removes superseded automatic history. When tasks are pruned, their journal
  entries are pruned too.
- Prune treats failed leaves as finished work. Release rejects failed tasks;
  claim resumes them under the same ID.

## [4.3.3] - 2026-08-14

### Fixed

- Binaries installed with `go install` now report their embedded module version
  instead of `dev`, so version-aware integrations recognize them.

## [4.3.2] - 2026-08-14

### Fixed

- The Go module path now includes its required `/v4` major-version suffix, so
  `go install github.com/sandover/ergo/v4/cmd/ergo@latest` resolves current
  releases instead of stopping at v1.2.0.

## [4.3.1] - 2026-08-14

### Added

- `ergo body <id> --append` atomically adds literal piped bytes to a task or
  epic body. Ergo adds no separator or newline, and empty append input is a
  no-op.

## [4.2.0] - 2026-07-29

### Added

- Interactive output now uses color to make task state, structure, and next
  actions easier to scan. The global `--color=auto|always|never` option provides
  predictable control.
- Automatic mode respects `NO_COLOR` and `TERM=dumb` and keeps pipes and
  redirects plain. Full documents retain their plain-text structure, and
  `show --body` remains an exact, undecorated body projection.
- `list --json` provides a small versioned task-picker projection for editor
  integrations.
- `info` reports the running executable, version, project root, and selected
  backlog paths for installation and editor-integration diagnostics.
- Status glyphs distinguish ready, waiting, doing, blocked, done, and canceled
  work consistently in readable terminal output.
- Ergo Backlog, a Preview VS Code extension, can browse a backlog and open the
  existing `show` document in native Markdown preview.

## [4.1.0] - 2026-07-28

Ergo 4.1 makes backlogs much harder to damage under crashes and concurrent
work. It also gives agents a lossless way to read and edit task bodies. Existing
Ergo 1 through 4 backlogs open in place without migration.

### Added

- `ergo show <id> --body` prints only the exact stored body for a task or epic.
  This enables lossless read-edit-write workflows without parsing the formatted
  `show` document or changing whitespace.

### Improved

- A command's changes are now validated, written, synced, and replayed as one
  transaction. A crash can no longer leave other agents observing half of a
  multi-step update.
- Ergo repairs only an interrupted final write. Complete malformed or unknown
  records now stop with the exact file and line instead of being mistaken for
  valid backlog history.
- `compact` now writes a deterministic, integrity-checked snapshot. Tasks,
  epics, dependencies, messages, results, and readable legacy lifecycle states
  survive the shorter log.
- Result attachments now resolve and verify project-contained regular files
  before recording consistent file and Git evidence, including in Git
  worktrees.
- Reads, mutations, claims, dependency changes, creation, pruning, and
  compaction now share one repository boundary. This removes divergent storage
  paths and makes future changes safer to implement.
- CLI commands, application outcomes, rendering, and process I/O now have
  explicit boundaries. Repeated in-process execution is reliable while the
  readable command-line contract stays unchanged.

### Compatibility

- Existing `backlog.jsonl`, `plans.jsonl`, and `events.jsonl` repositories
  continue using their current filename and open without migration.
- Released Ergo 1 through 4 logs are covered by immutable compatibility
  fixtures. Historical messages, results, `error`, and claimed-blocked states
  remain readable and survive compaction.
- Existing command workflows require no changes. Once Ergo 4.1 writes a
  transaction or snapshot record, older Ergo versions may no longer be able to
  read that log.

## [4.0.0] - 2026-07-26

Ergo 4 presents work as a dependency-aware backlog and makes its common
workflows direct enough to use without prior CLI context.

### Changed

- Create a task with `ergo new task "<title>" [--epic <id>]`; optional stdin is
  its body.
- Create an epic and its child tasks atomically with
  `ergo new epic "<title>" --file <path>`; optional stdin is free-form epic
  context.
- User-facing language consistently says backlog, task, dependency, and epic.
- Successful mutations report tangible resulting facts, including work that
  became ready.
- List output keeps state icons, ownership, and blockers without bracketed
  status labels.
- Root help and quickstart now form one complete, nonredundant manual. Generated
  command help stays focused on syntax and options, including stdin
  requirements.
- `--agent` belongs to `claim`; it is no longer shown or accepted globally.
- New repositories store events in `.ergo/backlog.jsonl`. Existing
  `plans.jsonl` and `events.jsonl` repositories continue in place.

### Removed

- Removed the `plan` command. Use `new epic`.
- Removed JSON creation input, including creation-time lifecycle state, claims,
  and results. Use positional titles, `--epic`, stdin bodies, `claim`, and
  lifecycle commands.

### Upgrade from 3.x

| 3.x | 4.0 |
| --- | --- |
| `ergo new task '{"title":"Add login"}'` | `ergo new task "Add login"` |
| `ergo new task '{"title":"Child","epic":"ABCDEF"}'` | `ergo new task "Child" --epic ABCDEF` |
| `ergo plan --file tasks.md '{"title":"Authentication"}'` | `ergo new epic "Authentication" --file tasks.md` |
| `ergo new task '{"title":"Fix CVE","claim":"model@host"}'` | `ID=$(ergo new task "Fix CVE")`<br>`ergo claim "$ID" --agent model@host` |
| Creation JSON with `state` or `result` | Create the task, then use `done`, `block`, `cancel`, or `release`, with `--result` when needed |
| `ergo --agent model@host claim ABCDEF` | `ergo claim ABCDEF --agent model@host` |

Existing event logs open without migration, including historical error and
claimed-blocked records. New writes continue in the repository's existing log
file; only newly initialized repositories use `backlog.jsonl`.

## [3.0.0] - 2026-07-22

Ergo 3 simplifies how agents read and update work.

### Changed

- Commands now print readable text for agents and humans. Remove `--json` from
  existing calls.
- Add lifecycle notes with repeatable `-m <message>` arguments.
- Lifecycle commands reject stdin. Use `body` to replace an existing body.
- Attach results with `--result <path>`; a separate summary is no longer needed.
- Remove dependency order with `unsequence`, symmetric with `sequence`.
- Messages and results append, preserving attempt history.

### Upgrade from 2.x

| Before | Now |
| --- | --- |
| `ergo --json <command>` | `ergo <command>` |
| `ergo done ID --summary "note"` | `ergo done ID -m "note"` |
| `printf ... \| ergo done ID` | `printf ... \| ergo body ID`<br>`ergo done ID` |
| `ergo sequence rm A B` | `ergo unsequence A B` |

Inline JSON remains creation input, and the event log remains JSONL. Existing
2.x logs open without migration, including distinct result summaries. Once
Ergo 3 writes a lifecycle message, older Ergo versions may no longer be able to
read that log.

## [2.0.1] - 2026-07-20

### Improved

- Clarified `--help` and `quickstart` for agents starting with no prior context.
- Added safer guidance for sending multiline bodies through stdin.

### Fixed

- Corrected the completion example to show claim cleanup in `updated_fields`.

## [2.0.0] - 2026-07-20

### Added

- Added direct lifecycle commands: `done`, `block`, `cancel`, and `release`.
- Added direct `title`, `body`, and `move` commands for focused task changes.
- Specific `claim` now resumes blocked, done, canceled, and legacy-error work while reusing the original task ID.
- Claim JSON now returns exact `next_commands` for every valid lifecycle exit.
- Lifecycle commands accept `--result <path>`, optional `--summary <text>`, and an optional piped body in one atomic mutation.

### Changed

- **BREAKING:** Existing-task mutation now uses intent-specific commands instead of positional mutation JSON.
- **BREAKING:** A claim exists exactly while state is `doing`; every forward lifecycle exit clears it.
- **BREAKING:** New commands no longer create `error`. Use `release` for retryable unfinished work or `block` for an identified impediment.
- **BREAKING:** Direct mutation JSON reports the command `kind`, current state, and only fields that actually changed in `updated_fields`. True no-ops return an empty array.
- Lifecycle commands establish their named postcondition directly from any applicable readable state instead of requiring intermediate transitions.

### Removed

- Removed the generic `set` command without an alias.
- Removed public creation of the legacy `error` state.
- There is no `reopen` command or operation that returns done or canceled work to unclaimed `todo`; use a specific `claim` when closed work resumes.

### Upgrade from v1

| V1 intent | V2 command |
| --- | --- |
| Set a claim or move to `doing` | `ergo claim <id> --agent <identity>` |
| Set `done` | `ergo done <id>` |
| Set `blocked` | `ergo block <id>` |
| Set `canceled` | `ergo cancel <id>` |
| Return doing, blocked, or legacy-error work to `todo` | `ergo release <id>` |
| Resume blocked, done, canceled, or legacy-error work | `ergo claim <id> --agent <identity>` |
| Replace `title` | `ergo title <id> <title>` |
| Replace a body from stdin | `printf ... | ergo body <id>` |
| Set or clear `epic` | `ergo move <id> <container-id>` or `ergo move <id> --root` |
| Attach a result while exiting | add `--result <path>` and optional `--summary <text>` to the lifecycle command |
| Attach a late result | repeat the task's current lifecycle command with `--result` |
| Record a retryable failed attempt | `ergo release <id>` with an optional body and result |
| Record a failure that needs intervention | `ergo block <id>` with an optional body and result |

### Compatibility

- Existing `plans.jsonl` and legacy `events.jsonl` repositories open without migration.
- Historical `error` and claimed-blocked tasks remain readable and survive compaction without semantic changes.
- A direct lifecycle command normalizes only the legacy task it addresses; older Ergo binaries may continue appending replayable events.

## [1.2.0] - 2026-07-18

### Added
- Ergo now runs natively on Windows for AMD64 and ARM64 systems.
- GitHub releases now include ZIP archives for both Windows architectures.
- Windows users with Go installed can install Ergo with `go install github.com/sandover/ergo/cmd/ergo@latest`.

### Improved
- File locking and event-log replacement now use platform-specific implementations on Windows and Unix.
- Result paths reject Windows root-relative forms that could escape the project directory.
- Locking and storage integration tests are now portable across supported operating systems.

### Compatibility
- Existing commands, JSON output, and task logs remain compatible.
- macOS and Linux installation and release artifacts are unchanged.

## [1.1.0] - 2026-07-08

### Improved
- Ergo now handles parallel agents more gracefully. When another Ergo process is working in the same repo, commands wait briefly instead of failing immediately.
- Claiming work is safer under contention: parallel agents can race for ready tasks without double-claiming the same item.
- Task updates now apply as one coherent command, so active agents are much less likely to see partial work in progress.
- `list` and `show` now read a consistent snapshot while other Ergo commands are running.

### Compatibility
- No workflow changes are required.
- Existing commands and JSON output shapes remain compatible.

## [1.0.0] - 2026-05-22

### Changed
- **BREAKING**: stdin to `new task` is now the task body (plain text or Markdown); metadata goes in the JSON argument.
- **BREAKING**: stdin to `set <id>` replaces the task body; metadata goes in the JSON argument.
- **BREAKING**: `plan --file <path>` takes a Markdown file split on `---` lines; each chunk becomes a child task.
- **BREAKING**: `result` replaces `result_path` / `result_summary` as the result field. Old logs are still readable.
- `--help` rewritten: state machine intro, "ready" semantics, workflow-first command order.

### Removed
- `ergo new epic` — use `ergo new task` with child tasks to form a container.
- `--body-stdin` flag — stdin is always the body when piped.
- `show --short` flag — use `ergo --json show <id>` for structured output.
- `claim --epic <id>` flag — use `ergo --json list --epic <id> --ready` to scope work.

## [0.11.2] - 2026-05-18

### Changed
- Redesigned `--help` for cold-start model comprehension: mental model up top,
  worked lifecycle example before command reference, trimmed command descriptions.
- Replaced FOR AGENTS prose with a 2-line RULES section (negative constraints only).
- Added "CHOOSE INPUT MODE" section to quickstart for multi-line body guidance.
- Clarified sequential ergo usage in the bundled planning skill.

### Fixed
- Models no longer agonize over heredocs vs printf vs jq for multi-line input;
  `--body-stdin` pattern is now demonstrated inline in `--help`.

## [0.11.1] - 2026-03-01

### Fixed
- `ergo plan` gives better typo hints in JSON input.
- Top-level typos now suggest top-level fields only (`title`, `body`, `tasks`).
- Typos inside task objects can now suggest task fields, including `after`.
- Common transposed typos like `aftre` now get the expected hint: `after`.

### Why this matters
- Less guesswork when writing plan JSON by hand.
- Fewer misleading “did you mean …” messages.

### Compatibility
- No command or flag changes.
- Unknown fields are still rejected; this only improves hint quality.
- Error shape is unchanged (`parse_error` + `invalid` map).

### Tests
- Added regression tests for top-level and nested typo hints so this behavior stays stable.

## [0.11.0] - 2026-02-28

### Added
- New `ergo plan` command to create a full feature plan in one step (epic + tasks + ordering) from a single JSON payload.
- Structured `--json` response for `plan` with the created epic, tasks, and dependency edges.

### Changed
- Multi-event writes now use atomic replacement, which avoids partial writes if something fails mid-operation.
- `compact` now uses the same atomic write path for consistency.
- Task runner descriptions in `Taskfile.yml` are clearer and more intent-focused.

### Fixed
- `ergo plan` now preserves title/body text exactly as provided, matching existing `new task` and `new epic` behavior.

### Why this matters
- You can create and sequence a real feature plan with one command instead of many manual steps.
- Failures are safer: plan creation no longer risks leaving partially-written state.

### Compatibility
- No removals or breaking flag changes in this release.
- `plan` follows strict JSON input validation and returns actionable `parse_error` / `validation_failed` responses.

### Tests
- Added unit, command-path, integration, and storage tests for `plan` behavior, validation failures, dependency semantics, and atomic rollback guarantees.

### Documentation
- Updated `ergo --help`, `ergo quickstart`, and `docs/spec.md` to cover `plan` behavior and JSON/error contracts.

## [0.10.3] - 2026-02-18

### Changed
- `show <id>` human output is Markdown-first while preserving the existing JSON show contract.

## [0.10.2] - 2026-02-18

### Fixed
- `show <task-id>` header metadata is now dense (no blank spacer lines between `epic`, `claim`, `created`, `updated`, dependency lines, and `Results`).

### Tests
- Added regression coverage for dense task-show headers to prevent spacing drift.

## [0.10.1] - 2026-02-18

### Changed
- `show <epic-id>` human output is now document-first: epic body first, compact child task rows second, metadata footer last.
- Epic child ordering in `show` now follows dependency order (matching `list`) instead of lexicographic ID order.

### Documentation
- `ergo quickstart` now explicitly notes that `ergo --json show <epic-id>` returns `epic` plus `children`, and each child includes `body`.

### Tests
- Added regression coverage for epic child ordering in both human and JSON `show` output.
- Added regression coverage for document-first epic layout and for keeping task-level `show` formatting unchanged.

## [0.10.0] - 2026-02-16

### Changed
- Event log file renamed from `events.jsonl` to `plans.jsonl` for clarity.
- Existing repositories with `events.jsonl` continue to work (backwards compatible).
- New repositories initialized with `ergo init` will use `plans.jsonl`.

## [0.9.3] - 2026-02-05

### Fixed
- `list` now shows progress context in active epics.
- `--body-stdin` accepts empty bodies and supports TTY input.

### Documentation
- Add suggested git hooks and pre-push CI parity hook docs.
- Update agent structured-output hints.

## [0.9.2] - 2026-02-03

### Added
- `--body-stdin` mode for `new`/`set`: stdin is treated as literal body text; metadata is passed via flags.
- `claim --json` now includes an additive `reminder` field.

### Changed
- **BREAKING:** Replace `dep` with `sequence` for dependency ordering.
  - Old: `ergo dep A B` (A depends on B)
  - New: `ergo sequence B A` (B then A; same relationship)
  - New: `ergo sequence A B C` for ordered chains
  - New: `ergo sequence rm A B` removes the implied edge
- `claim` output now includes a reminder: “When you have completed this claimed task, you MUST mark it done.”

### Documentation
- Align README, `ergo --help`, and `ergo quickstart` with the supported input patterns (JSON stdin, `--body-stdin`, and flags-only when stdin is a TTY).

## [0.9.1] - 2026-02-02

### Changed
- `list` summaries now match the active view scope (e.g., `--ready` only reports ready counts).
- `list --epic <id>` now includes done/canceled children by default (unless `--ready` is set).
- `list --epics` output uses the same visual language as the main list view.

### Fixed
- `list` now renders consistent empty-state messages for view-scoped filters.
- `list` rejects conflicting flags (e.g., `--ready` + `--all`) with a clear error.

### Documentation
- Refresh list examples and screenshots to match the updated list rendering.

### Tests
- Expand `list` integration coverage for empty states, summaries, and `--json` variants.
## [0.9.0] - 2026-01-31

### Added
- `prune` command to remove closed work (logical delete). Default is dry-run; run with `--yes` to apply. Only `done`/`canceled` tasks are pruned, then any now-empty epics.
- Human-friendly prune output with color, icons (✓ ✗ Ⓔ), and clear messaging matching `ergo list` style.

### Changed
- Clarify retention story: `prune` is logical removal; `compact` physically rewrites the log.

## [0.8.0] - 2026-01-30

### Changed
- **BREAKING:** Remove `worker` from the domain model, CLI I/O, and tree rendering.
- **BREAKING:** Remove `list --blocked` flag; use `list` or `list --ready`.
- JSON stdin parsing is strict (unknown keys rejected) and enforces single-value input.
- `claim` supports `--epic` filtering when claiming oldest ready work.

### Fixed
- `list --ready` no longer shows completed tasks in human output.

### Tests
- Add coverage for epic-filtered claiming and strict JSON parsing edge cases.

## [0.7.2] - 2026-01-30

### Fixed
- `init` is idempotent and now repairs missing `.ergo/lock` or event log file when `.ergo/` already exists.
- `new`/`set`/other write commands auto-create missing `.ergo/lock` on demand.
- Event log parsing tolerates a truncated final line and reports corruption with file+line context (including git conflict marker hints).

### Tests
- Reduce flakiness in concurrent-claim tests by retrying only on actual lock contention.

## [0.7.1] - 2026-01-30

### Documentation
- Clarify that agent claimant identity should be <model>@<hostname>.
- Remove personal identifiers from docs and examples.

### Tests
- Use generic example claimant identities in fixtures.

## [0.7.0] - 2026-01-30

### Changed
- **BREAKING:** Removed `--lock-timeout`; locking is now fail-fast.
- **BREAKING:** Removed `--readonly` flag and read-only guardrails.
- `claim`: simplify flow and provenance in CLI output.
- `show`: display epic children in output.

### Documentation
- Add file headers for navigation.

### Refactor
- Extract helpers in `show` command.

## [0.6.0] - 2026-01-29

### Changed
- **BREAKING:** Title and body are separate fields (no implicit title-from-body).
- **BREAKING:** Removed `next`; use `claim` (no args) to claim oldest READY task.
- Legacy archives without titles are auto-migrated from the first non-empty, non-heading body line.
- JSON outputs now carry explicit title/body fields where applicable.

### Fixed
- List rendering: added proper spacing for epic titles

## [0.5.8] - 2026-01-19

### Fixed
- List rendering now skips heading-only first lines and falls back to the first meaningful line.
- Tree view layout now uses a single build/measure/truncate pipeline for stable ID alignment.
- Tree view alignment refactor with explicit ID layout contract and consistent margins

## [0.5.7] - 2026-01-19

### Fixed
- CI lint now uses pinned golangci-lint; JSON error output checks WriteJSON errors
- Tree view: collapsed epic IDs align and render in default color

### Documentation
- Clarify that epics have no intrinsic state (derived from child tasks)

## [0.5.6] - 2026-01-18

### Added
- `set`: implicit claim when transitioning to `doing`/`error`

### Changed
- `list`: default to active tasks; leaner JSON output

## [0.5.5] - 2026-01-18

### Changed
- `show`: render Markdown in TTY output (via Glamour)

## [0.5.4] - 2026-01-16

### Added
- `Taskfile.yml` for common dev workflows

### Changed
- CI linting modernized; quickstart tightened for agent consumption

## [0.5.3] - 2026-01-16

### Fixed
- CLI: enable Cobra `--version` flag; CI build path updated

## [0.5.2] - 2026-01-16

### Changed
- Adopt Cobra CLI and standard Go project layout; update goreleaser config

## [0.5.1] - 2026-01-16

### Fixed
- `compact` command now preserves body updates (previously only kept original body text)
- `compact` now preserves `updated_at` even when the last event was a no-op (state/body/worker unchanged)
- `compact` now preserves epic assignment changes (avoids treating the latest epic as the created epic)

## [0.5.0] - 2026-01-15

### Changed
- **BREAKING:** `list --json` now returns bare array `[...]` instead of `{"tasks":[...]}`
  - Consistent with `show --json` which returns bare object
  - Simpler pattern: list returns array, show returns object
  - Update your scripts: `jq '.tasks[]'` → `jq '.[]'`
- Help text now includes JSON OUTPUT section showing list and show response structures
- Help text compressed for better information density (consolidated examples, compacted schema)

## [0.4.5] - 2026-01-15

### Fixed
- Tree view: Long annotations (e.g., `@claimer` with long hostname) no longer cause task IDs to wrap to next line

## [0.4.4] - 2026-01-15

### Changed
- **Derived epic state:** Epics no longer have intrinsic state; state is computed from child tasks
- **Tree view cleaner:** Canceled tasks hidden by default; done epics collapse to `✓ Epic [N tasks]`
- `list --all` shows everything (canceled tasks, expanded done epics)
- JSON output always includes all tasks (agents filter themselves)

### Fixed
- `set` now rejects state/worker/claim on epics with clear error messages
- JSON `list` was returning empty array when tasks existed (filtering bug)

### Added
- `--all` flag for `list` command
- Unit tests for derived epic state, filtering/collapsing logic
- Integration tests for epic validation and JSON output completeness

## [0.4.2] - 2026-01-15

### Fixed
- **Title not stored:** Tasks/epics now correctly store title as first line of body (was storing body only, losing title)
- **`ergo set` silent:** Now prints task ID on success for agent confirmation

### Changed
- `ergo list --epics` now shows only epics (simple list format) instead of full tree
- Consolidated duplicate `extractTitle`/`firstLine` functions

### Added
- "FOR AGENTS" section in `--help` with explicit `--json` guidance
- Heredoc warning in `--help` for multi-line JSON bodies (prevents shell corruption)
- Test coverage for title+body storage and set output

## [0.4.1] - 2026-01-14

### Added
- Performance benchmarks and regression guards (`go test -bench=.`)
- CI improvements: multi-OS testing, race detection, linting

### Changed
- Documentation rewrite: agent-first framing, cleaner README, deduplicated quickstart

## [0.4.0] - 2026-01-14

### Changed
- **BREAKING:** `body` field is now required for `new task` and `new epic`

### Added
- Multi-line body examples in documentation

## [0.3.1] - 2026-01-14

### Fixed
- Documentation examples now use correct 6-char base32 ID format

## [0.3.0] - 2026-01-14

### Changed
- **BREAKING:** All input now via JSON stdin only (removed positional args, `--file`, `-`)
- Simplified API: one way to do things

### Removed
- Positional argument input for titles
- `--file` flag
- `-` stdin shorthand

## [0.2.0] - 2026-01-13

### Added
- Tree view for `list` command with hierarchical display
- Aligned columns and visual hierarchy in output

## [0.1.3] - 2026-01-13

### Fixed
- CI: pass `HOMEBREW_TAP_GITHUB_TOKEN` to goreleaser

## [0.1.2] - 2026-01-13

### Fixed
- Version injection via ldflags at build time

## [0.1.1] - 2026-01-13

### Changed
- Extract help/quickstart text to embedded `.txt` files

## [0.1.0] - 2026-01-13

### Added
- Initial release
- Tasks and epics with dependencies
- Append-only JSONL storage in `.ergo/`
- Concurrent-safe claims with `flock(2)`
- `list`, `show`, `new`, `set`, `next`, `dep` commands
- Human vs agent task filtering (`--as`)
- Task results/artifacts as project file references
- State machine with enforced transitions
- Epic-to-epic dependencies

[Unreleased]: https://github.com/sandover/ergo/compare/v6.0.7...HEAD
[6.0.7]: https://github.com/sandover/ergo/compare/v6.0.6...v6.0.7
[6.0.4]: https://github.com/sandover/ergo/compare/v6.0.3...v6.0.4
[6.0.3]: https://github.com/sandover/ergo/compare/v6.0.2...v6.0.3
[6.0.2]: https://github.com/sandover/ergo/compare/v6.0.1...v6.0.2
[6.0.1]: https://github.com/sandover/ergo/compare/v6.0.0...v6.0.1
[6.0.0]: https://github.com/sandover/ergo/compare/v5.0.3...v6.0.0
[5.0.3]: https://github.com/sandover/ergo/compare/v5.0.2...v5.0.3
[5.0.2]: https://github.com/sandover/ergo/compare/v5.0.1...v5.0.2
[5.0.1]: https://github.com/sandover/ergo/compare/v5.0.0...v5.0.1
[5.0.0]: https://github.com/sandover/ergo/compare/v4.3.3...v5.0.0
[4.3.3]: https://github.com/sandover/ergo/compare/v4.3.2...v4.3.3
[4.3.2]: https://github.com/sandover/ergo/compare/v4.3.1...v4.3.2
[4.3.1]: https://github.com/sandover/ergo/compare/v4.2.0...v4.3.1
[4.2.0]: https://github.com/sandover/ergo/compare/v4.1.0...v4.2.0
[4.1.0]: https://github.com/sandover/ergo/compare/v4.0.0...v4.1.0
[4.0.0]: https://github.com/sandover/ergo/compare/v3.0.0...v4.0.0
[3.0.0]: https://github.com/sandover/ergo/compare/v2.0.1...v3.0.0
[2.0.1]: https://github.com/sandover/ergo/compare/v2.0.0...v2.0.1
[2.0.0]: https://github.com/sandover/ergo/compare/v1.2.0...v2.0.0
[1.2.0]: https://github.com/sandover/ergo/compare/v1.1.0...v1.2.0
[1.1.0]: https://github.com/sandover/ergo/compare/v1.0.0...v1.1.0
[1.0.0]: https://github.com/sandover/ergo/compare/v0.11.2...v1.0.0
[0.11.0]: https://github.com/sandover/ergo/compare/v0.10.3...v0.11.0
[0.10.3]: https://github.com/sandover/ergo/compare/v0.10.2...v0.10.3
[0.10.2]: https://github.com/sandover/ergo/compare/v0.10.1...v0.10.2
[0.10.1]: https://github.com/sandover/ergo/compare/v0.10.0...v0.10.1
[0.10.0]: https://github.com/sandover/ergo/compare/v0.9.3...v0.10.0
[0.9.3]: https://github.com/sandover/ergo/compare/v0.9.2...v0.9.3
[0.9.2]: https://github.com/sandover/ergo/compare/v0.9.1...v0.9.2
[0.9.1]: https://github.com/sandover/ergo/compare/v0.9.0...v0.9.1
[0.8.0]: https://github.com/sandover/ergo/compare/v0.7.2...v0.8.0
[0.7.2]: https://github.com/sandover/ergo/compare/v0.7.1...v0.7.2
[0.7.1]: https://github.com/sandover/ergo/compare/v0.7.0...v0.7.1
[0.7.0]: https://github.com/sandover/ergo/compare/v0.5.8...v0.7.0
[0.6.0]: https://github.com/sandover/ergo/compare/v0.5.8...v0.6.0
[0.5.8]: https://github.com/sandover/ergo/compare/v0.5.7...v0.5.8
[0.5.7]: https://github.com/sandover/ergo/compare/v0.5.6...v0.5.7
[0.5.6]: https://github.com/sandover/ergo/compare/v0.5.5...v0.5.6
[0.5.5]: https://github.com/sandover/ergo/compare/v0.5.4...v0.5.5
[0.5.4]: https://github.com/sandover/ergo/compare/v0.5.3...v0.5.4
[0.5.3]: https://github.com/sandover/ergo/compare/v0.5.2...v0.5.3
[0.5.2]: https://github.com/sandover/ergo/compare/v0.5.1...v0.5.2
[0.5.1]: https://github.com/sandover/ergo/compare/v0.5.0...v0.5.1
[0.5.0]: https://github.com/sandover/ergo/compare/v0.4.5...v0.5.0
[0.4.0]: https://github.com/sandover/ergo/compare/v0.3.1...v0.4.0
[0.3.1]: https://github.com/sandover/ergo/compare/v0.3.0...v0.3.1
[0.3.0]: https://github.com/sandover/ergo/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/sandover/ergo/compare/v0.1.3...v0.2.0
[0.1.3]: https://github.com/sandover/ergo/compare/v0.1.2...v0.1.3
[0.1.2]: https://github.com/sandover/ergo/compare/v0.1.1...v0.1.2
[0.1.1]: https://github.com/sandover/ergo/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/sandover/ergo/releases/tag/v0.1.0
