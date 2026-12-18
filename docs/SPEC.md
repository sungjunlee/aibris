# aibris Engineering Spec

This is the current CLI, safety, and execution contract for this checkout.
[JSON_SCHEMA.md](JSON_SCHEMA.md) owns JSON shapes and reason codes;
[INSTALL.md](INSTALL.md) and [WINDOWS.md](WINDOWS.md) own release/install trust
and platform assurance. Dated design and audit notes preserve past decisions;
[ROADMAP.md](ROADMAP.md) distinguishes tagged releases from unreleased work.

## Goal

`aibris` is a single-binary CLI for scanning and cleaning disk debris created by
AI-assisted development workflows: temporary worktrees, dependency folders,
build caches, package caches, and AI tool logs.

The product stance is conservative cleanup for development machines. The CLI
does four things: discover development debris, report structured data, preview
filtered targets, and delete only inside conservative safety boundaries. Human
or AI-guided judgment usually happens outside the CLI. Guided worktree review
already covers every tool's active units. It remains a conservative review
surface and still uses the normal preview and confirmation path before deletion.

## Non-goals

- General Mac system maintenance, app uninstall, daemon scheduling, or GUI.
- Git worktree creation, branch deletion, or arbitrary repository management.
- Deleting arbitrary user-provided paths.
- Broad system cleanup outside development debris conventions.
- Automatic inference that recent or ambiguous files are safe to delete.
- Competing with general-purpose cleaners on global tool caches and
  `node_modules`. aibris scans those so `scan` is a complete picture of one
  home, but coverage there is complementary, not a product objective; the
  product subject is agent-produced state (worktrees, session stores,
  recorded-cwd agent state).

## Functional Requirements

### FR1 - `aibris scan`

- Run all registered `DebrisProvider` adapters.
- Run providers with bounded parallelism so slow discovery in one category does
  not block unrelated categories from starting.
- Continue scanning when a non-context adapter error occurs; write
  `scan:<tool>:<error>` to stderr.
- Return context cancellation and deadline errors immediately.
- `Size` measures apparent bytes: sum non-directory entry lengths, count sparse
  files at logical length, and count regular hardlinks once per (device, inode)
  within each target when Unix `FileInfo.Sys()` exposes `syscall.Stat_t`. Windows
  and unavailable identity count per path; different targets are measured
  independently. Root symlinks are followed; nested symlinks count at their own
  length without following them. Directory metadata is excluded. Report-only size can be
  partial when entries are unreadable; incomplete activity evidence still
  refuses safety approval. Cache, worktree, strip, reclaim estimates, and size
  thresholds share this contract. `PhysicalTotalBytes` deduplicates outer
  owners, not allocated blocks; neither size field guarantees reclaimed disk
  space.
- Sort discovered items by size descending.
- Print progress for human-readable scans to stderr. Interactive terminals use
  a single-line spinner summary; non-interactive output stays quiet except for
  provider failure lines suitable for logs.
- Print a human-readable summary, category breakdown, largest items, and next
  command suggestions after scanning.
- On Darwin, when the home volume is tight or critical and local APFS snapshots
  exist, include an opt-in `clean --apfs-snapshots` planning warning in `next`;
  snapshot listing failure stays silent and scan never thins snapshots.
- For empty scans, print an explicit zero-item summary and exit 0.
- Support `--json` for machine-readable agent workflows.
- Support repeated `--root` flags. Roots default to `$HOME`, may use `~`, must
  resolve under `$HOME`, and are sorted/deduplicated before scanning.

### FR2 - `aibris scan --json`

Output contains:

- `worktrees`: the compatibility field for all debris items. Entries may be
  non-worktree debris.
- `summary.total_count`
- `summary.total_size`
- `summary.physical_unit_count`
- `summary.physical_total_bytes`
- `summary.by_category`
- `summary.by_tool`
- item-level `physical_target_id` linking evidence rows to a document-local physical unit (`target-N`)
- item-level `status`, `classification`, `risk`, and `reason` fields for agent
  decisions; `classification` is `live`, `orphaned`, or `undetermined` for
  `agent-state` and omitted for other categories
- item-level `source` for path-derived or exact-registered worktree owners
- item-level `cleanup_kind` and `cleanup_command` fields for cleanup execution

The schema is documented in `docs/JSON_SCHEMA.md`.

The read-only retention projection is specified separately in
docs/PROTECTED_RETENTION.md and ships as the additive top-level `retention`
JSON object. It is a non-`worktrees` surface; its aggregate rows are not
`DebrisInfo` values and never enter physical summary accounting, cleanup
eligibility, or the last-scan cache's debris completeness.

### FR3 - `aibris clean`

`clean` scans, filters, and then previews or deletes matching targets. It
accepts no positional arguments. An unknown word, a path-shaped operand, or an
operand after `--` is invalid usage and stops the command before scanning or
deletion. The operand is not a cleanup target. Repeatable `--root` is the
supported scope.

Flags:

| Flag | Default | Behavior |
| ------ | --------- | ---------- |
| `--age`, `-a` | `7d` | Classic cleanup includes only items older than this duration. In guided cleanup an explicit value changes only the minimum idle age. Supports `h`, `d`, `w`, `mo`, and `y`; Go duration units such as `m` and `s` are also accepted. Must be positive. |
| `--category`, `-c` | empty | Comma-separated category filter. Empty means all categories allowed by `--risky`. |
| `--tool`, `-t` | empty | Comma-separated tool filter. Empty means all tools. |
| `--root` | `$HOME` | Repeatable scan root. Each root must resolve under `$HOME`. |
| `--dry-run` | `false` | Preview targets without deleting. |
| `--json` | `false` | With `--dry-run`, emit the versioned path-redacted `clean_plan` JSON document. Non-dry-run JSON requires `--force` or `--interactive`, always uses the classic route, and emits a versioned path-redacted `clean_receipt` for the plan executed in the same process; `--guide` is rejected before scan or mutation. It never accepts a replayed plan or receipt. |
| `--include-paths` | `false` | With `--json` or `--receipt-file`, opt in to explicit target/logical paths, projects, and cleanup commands. |
| `--receipt-file` | empty | Write the versioned `clean_receipt` execution document to this path, owner-only and truncating an existing file. Supported on the guided route (stdout stays the human review surface) and on the `--json` route (the file matches the receipt on stdout). It requires an execution run: `--dry-run` and the classic human route are refused, the classic refusal happening before any mutation even when the route settles on classic only after the scan. It does not make non-dry-run `--json --guide` executable, and it never accepts a replayed receipt. A target declined at a guided `--interactive` prompt is reported as a non-requested `skipped` with reason `not_confirmed`, exactly as on the `--json --interactive` route, so a decline changes neither the receipt status nor the run's exit status. |
| `--interactive`, `-i` | `false` | Confirm each item before deleting. |
| `--risky` | `false` | Include risky categories such as AI logs. |
| `--include-active-worktrees` | `false` | Classic-route selector that adds active Git worktrees to cleanup candidates. Guided review can select an active unit without this flag. Setting the flag keeps the classic route unless `--guide` is also set. It does not skip hard locks or other safety checks. |
| `--agent-state-grace` | `24h` | Minimum idle age before a proof-classified orphaned `agent-state` entry joins the default selection. `0` disables the floor; the value must be non-negative. It gates only default selection of orphaned `agent-state` and is independent of `--age`, which never applies to that category. An entry inside the floor is excluded from the candidate set, so cleaning it requires rerunning with a lower or zero value. |
| `--force`, `-f` | `false` | Skip the final confirmation prompt. It does not bypass hard locks or force Git worktree removal. |
| `--guide` | `false` | Force the guided worktree cleanup flow. When category/tool filters are omitted, it implies `--category worktree` and leaves the tool filter empty, so every tool's active worktrees are admitted. When age is omitted, guided cleanup uses a 3-day minimum idle age; explicit `--age` changes only that value. With `--json`, it is supported only with `--dry-run`; execution JSON rejects it. |
| `--no-guide` | `false` | Keep the classic cleanup audit/executor route even when active worktree pressure would open guided review. |
| `--strip` | `false` | Remove inventoried regenerable subtrees from protected worktree units without deleting the unit, its branch, or uncommitted work. See [CATEGORY.md](CATEGORY.md#filter-semantics). |
| `--pressure` | `false` | Select official regenerable caches younger than `--age`. The same cache-age relaxation also runs automatically when the home volume is at least 95% used. |
| `--exclude` | empty | Repeatable path or glob under the scan roots. Hides matches from discovery, never matches ancestors, and never authorizes deletion. A configured ignore file that exists but cannot be read fails the command instead of being treated as empty. The JSON shape is in [JSON_SCHEMA.md](JSON_SCHEMA.md#exclusions-object). |
| `--protect-path` | empty | Repeatable clean-only path under the scan roots. Protects that path and every outer owner that contains it from delete and strip; protected items stay in the plan. The JSON shape is in [JSON_SCHEMA.md](JSON_SCHEMA.md#protect_paths-object-additive-clean-only). |
| `--apfs-snapshots` | `false` | Opt-in APFS local-snapshot thinning on macOS. Never the default clean or strip path. Receipt hints are in [JSON_SCHEMA.md](JSON_SCHEMA.md#clean-execution-receipt). |

The planned repeatable `--retention-bucket <store_id>@<YYYY-MM>` spelling is
reserved by `docs/PROTECTED_RETENTION.md` but remains parked (no execution
layer ships with the read-only inventory) and is therefore intentionally
absent from this table. Current selectors do not authorize protected-content
retention.

The stable documented CLI, JSON, default, and exit-status surfaces for this
0.x series are defined in [COMPATIBILITY.md](COMPATIBILITY.md).

Behavior:

1. Parse and validate `--age` and `--agent-state-grace`. `--age` must be
   positive; `--agent-state-grace` must be non-negative, where `0` disables the
   agent-state idle floor.
2. Warn when classic `--age` is shorter than one hour. The warning describes
   the broadened minimum-age eligibility only within the selected category/tool
   scope and explicitly preserves risky-category, active-worktree, agent-state,
   overlap, and Git safety protections.
3. Obtain scan results from a fresh compatible scan cache or by scanning providers.
4. Choose guided or classic cleanup. Classic cleanup applies category and tool
   selectors plus category-specific eligibility: age, risky status, and
   worktree health for ordinary debris, or proof-based classification plus the
   `--agent-state-grace` default-selection floor for `agent-state`. The classic
   `--age` filter does not apply to `agent-state`.
   Guided cleanup builds physical cleanup units, collects Git and activity
   evidence, and applies the hierarchical policy below.
5. Guided cleanup merges the accepted worktree selection and the classic
   candidates into one unified cleanup plan: rows, physical targets, and
   containment components share a single selection state, hard-lock dominance
   covers every category, and nested paths stay evidence rather than
   additional deletion targets. Human review and JSON projection consume this
   same domain plan. Selected targets retain typed snapshots and overlap/Git
   evidence through batch ordering, per-item confirmation, and receipt
   projection; missing or duplicate prepared identities fail closed. Guided
   receipts use the same typed prepared-target binding as JSON execution.
   Execution carries the identity captured before confirmation without
   resolving the target path again. Missing or duplicate outcome identities
   are invariant errors; after mutation, known outcomes remain in the emitted
   receipt, affected targets fail explicitly, and the run exits non-zero.
   A mixed selection (guided worktrees plus classic candidates) gets one combined toggle review; a pure guided
   selection is settled by the guided prompt.
6. Print the unified cleanup review (guided route) or the classic audit
   (classic route) with policy, scan source, physical totals, and skipped
   reasons. Dry-run and execution render the same plan; only the explicit
   execution gate differs.
7. If no targets match, print `No items to clean.` and exit 0.
8. If `--dry-run` is set, print targets and total candidate space without deleting.
9. If `--interactive` is set, ask per item.
10. Before execution the unified plan validates its evidence: partial scan
    evidence or an expired evidence window fails closed, and locked components
    are never selected. If not forced, print the target plan and ask for one
    final confirmation.
11. Delete ordinary and orphaned targets through cleaner safety checks. Delete
    active worktree members through the Git-aware executor.
12. Print a cleanup receipt with removed, partial, and failed unit counts,
    truthful freed bytes, protected/skipped totals, and nested obligation
    lineage for every prepared overlap component.

Last-scan cache reuse requires all four compatibility axes:

- exact normalized scan roots
- freshness no older than 5 minutes, with future timestamps rejected
- the explicit cache revision stored as `schema_version`
- a deterministic identity of the concrete provider registry membership

The provider identity is a sorted multiset of concrete registered Go types:
provider order does not affect it, while adding, removing, or registering a
concrete provider more than once does. A legacy snapshot without the identity
and a snapshot with a mismatched identity are incompatible, so `clean` takes
the same visible live-scan path used for stale, revision-mismatched, or
root-mismatched snapshots. This identity does not detect behavior changes
inside an unchanged concrete provider. Maintainers must bump the explicit cache
revision for those changes.

Concrete provider identity is module-path scoped: each member is keyed by
`reflect.Type.PkgPath()` plus its type name. Renaming or forking the module
changes every identity derived from that provider set, which safely
over-invalidates the cache — it forces a redundant live scan and never
silently reuses inventory produced under a different module path.

Compatibility is necessary but not sufficient to reuse a cached target. Every
target must carry filesystem identity and type evidence captured by the scan.
Cache loading revalidates that evidence; a missing, replaced, type-changed,
symlink, Windows reparse-point, or otherwise unverifiable target makes the
snapshot incompatible and forces a live scan. A live result also carries the
same evidence into cleanup preparation. Before selection, `clean` refreshes the
current modification time. After overlap safety refresh and immediately before
mutation, it verifies identity, type, modification time, and age again. Evidence
failure protects the affected target rather than trusting stale scan state.
Activity-derived age checks require a complete tree walk; unreadable or vanished
entries and cancellation cannot authorize mutation. Identity and modification
time are checked again after that walk. Cancellation is checked after the final
barrier and before each mutation, while receipts retain completed reclamation.

Orphaned-worktree execution separately re-derives current Git authority before
confirmation and immediately before removal. Every member must remain orphaned,
with the same member identity and regular `.git` marker identity/content/mtime.
Restored gitdirs, new members, malformed or symlinked markers, or active members
refuse deletion with `worktree_evidence_changed`. Cached orphan status is never
promoted into an active-worktree removal route; rescan and review a new plan.

For `agent-state`, `classification` remains proof-based rather than age-based.
An entry is `orphaned` only once every usable recorded working directory is
proven absent, which proves the associated work is gone and resume is already
impossible; any live path keeps the entry `live`, and inconclusive evidence
keeps it `undetermined`. The classic `--age` filter still
does not apply. `--agent-state-grace` uses `item.ModTime` as a separate recency
floor for default selection. For an agent-state store, `item.ModTime` is the
newest modification found anywhere inside it, taken as the later of the store
directory's own mtime and its in-tree activity, so a session still appending to
an existing file counts as recent; `item.PathModTime` carries the store
directory's own mtime for the tamper checks. An orphan inside that window is
kept out of the selection candidate set rather than protected: it stays visible
as non-selected plan evidence but is not offered as a toggleable row anywhere,
and cleaning it requires rerunning with a shorter or
zero `--agent-state-grace`, or waiting for the floor to elapse. Its JSON
`policy_decision` is `reviewable`, meaning "not selected by default". The floor
is independent of classic `--age`, but its configured value is also rechecked
against fresh in-tree activity at the pre-mutation barrier. When enabled,
incomplete activity evidence or a resumed session refuses cleanup. The
registered agent-state revalidator must also prove the entry is still orphaned.
`live` and `undetermined` remain protected.

Absence is proven only when the recorded cwd is still missing after the proof
and the nearest existing ancestor is inside an available home or temporary
tree and shares a volume identity with its parent. A cwd that exists when the
proof observes it, or that reappears before the proof is accepted, is not
absent. That recheck is not atomic against a later restore.
Unix obtains that identity from filesystem device metadata; Windows obtains the
volume path with `GetVolumePathNameW`. A volume boundary, unresolvable link, or
volume lookup failure yields `undetermined` rather than deletion eligibility.

Command-backed cleanup:

- `cleanup_kind=command` uses argv-only execution with `exec.CommandContext`.
- No shell string execution is allowed.
- Inventory `cleanup_command` is a claim: argv and the cache environment are
  re-derived from the live catalog after matching tool, category, and canonical
  target. Removed or changed recipes refuse execution with
  `cleanup_recipe_changed`, without path fallback.
- A missing authorized executable (`exec.ErrNotFound`) may fall back to gated
  path removal for the scanned item; authorization is rechecked at that
  boundary too. Other lookup errors, including `exec.ErrDot` when the
  executable is found relative to the current directory, are command failures
  and do not remove the path.
- Homebrew cache cleanup removes only the verified cache path through
  `safedelete`, without running a broader Homebrew cleanup command.
- npm cleanup likewise removes only the verified `_cacache` path through
  `safedelete`. It does not run npm, so no diagnostics are written to the sibling
  `_logs` directory. Cached inventories with the old npm command refuse as
  changed recipes and need a fresh scan.
- Go cleanup removes only the verified GOCACHE directory through `safedelete`,
  without invoking `go`. This prevents Go telemetry counter writes/uploads and
  toolchain/module/workspace access during cleanup. Go's [telemetry documentation](https://go.dev/doc/telemetry)
  describes local counter collection and opt-in uploads; no telemetry setting
  or process environment pinning is needed when the tool is not started.
  Removal includes `fuzz`, `README`, and `trim.txt`, matching the scanned size.
  Go [recreates the cache directory and README on next use](https://go.dev/src/cmd/go/internal/cache/default.go).
  The cache root itself is removed (unlike `go clean -cache`), so custom
  permissions or ACLs on it are not preserved when Go recreates it.
  An environment or GOENV-file GOCACHE is accepted only with a regular,
  non-symlink `README` whose content starts with
  `This directory holds cached build artifacts from the Go build system.`
  (Go's `cacheREADME` in the same source). Invalid overrides are not targets;
  the default `os.UserCacheDir()/go-build` needs no signature. Both default and
  override paths must have a Go-only top-level layout: regular files `README`,
  `trim.txt`, `testexpire.txt`, `log.txt`, and Finder's `.DS_Store`; a `fuzz`
  directory; and directories
  matching `^[0-9a-f]{2}$`. This follows Go's
  [cache implementation](https://go.dev/src/cmd/go/internal/cache/cache.go) and
  [clean implementation](https://go.dev/src/cmd/go/internal/clean/clean.go).
  Any other top-level entry, symlink, wrong file type, or unreadable layout
  excludes the directory from the cleanup allowlist, even under cache-age
  relaxation. An existing non-symlink, non-reparse-point directory rejected by
  layout appears in scan with its measured bytes and specific cause; overrides
  without the README signature remain hidden. Cleanup reports the row as
  `skipped` with `go_cache_unverified`, excluding its bytes from `selected_bytes`
  while retaining them in scan totals. Eligibility rechecks the live catalog,
  including for cached rows: a still-rejected layout cannot authorize Go cache
  selection with a minimal age, pressure relaxation, or `--force`; a now-valid
  layout uses normal eligibility. Existing overlap policy still applies when a
  different provider independently selects the same physical path: the Go row
  keeps `policy_decision=skipped` but inherits the selected physical target's
  `decision`, and that target's bytes count toward `selected_bytes`.
  The layout check reads only one directory level.
  Execution rechecks the live path, override signature, and layout at the
  mutation boundary; newly added foreign entries refuse removal. Inventories
  with the former Go command refuse as `cleanup_recipe_changed`; scan again.
- Catalog caches using path removal (including Go, npm, and Homebrew) with a
  symlink or reparse point (Windows junction) leaf are skipped by cleanup
  eligibility. Human dry-run audits explain that removing the link leaves
  target bytes behind; JSON plans report
  `cache_leaf_symlink`, with zero selected targets/bytes for that cache. Scan
  inventory still measures the referent. The execution-time leaf check remains
  authoritative and refuses a symlink or reparse point introduced after
  planning. Ordinary directories and the uv command route retain their policy.
- Commands that run and fail do not fall back silently.
- Context cancellation must stop command execution.

Human `clean` output must include a cleanup audit before deletion:

- roots and policy (`age`, `risky`, active worktree policy)
- scan source (`live` or `cached, <age> old`)
- scan summary with physical found, eligible, and protected/skipped totals plus
  logical evidence-row count
- category rows with physical found, eligible, protected/skipped, evidence, and
  main reason
- target plan with reason text and zero-byte nested evidence before confirmation
  or dry-run completion
- cleanup receipt after execution with removed, partial, and failed unit counts,
  truthful owner-only freed bytes, protected/skipped totals, and each nested
  obligation's path, tool, reason, and revalidation outcome

The audit is human output only. `scan --json` remains the machine-readable
inventory surface, while `clean --dry-run --json` emits the shipped
machine-readable cleanup plan and non-dry-run `clean --json` emits the shipped
execution receipt, including cancellation semantics. `--receipt-file` writes
that same execution receipt to an explicit sink. A symlink, reparse-point,
or other non-regular leaf is refused before mutation. The write stays in
the directory checked beforehand, so retargeting a parent symlink or
replacing the leaf with an alias cannot move the document onto a removed
target. Replayable manifests remain future work: a receipt, on stdout or
on disk, describes only the plan executed by its current process and can
never authorize a later execution.

The phase-1 JSON cleanup route also fails closed before emitting `clean_plan`
when the scan is partial. Therefore an emitted cleanup plan always reports
`evidence.complete: true`; partial scan documents remain a `scan --json`
surface, not cleanup authorization.

Default guided worktree cleanup:

- Plain `clean` and `clean --dry-run` build a guided plan when no classic
  selector is supplied, at least one validated active cleanup unit exists, and
  pressure across every tool's active worktrees is at least 256 MB or three
  units. Routing does not require an initially recommended row, so
  protected-only pressure is still reviewable. Non-Codex active units already
  enter this review.
- Classic selectors such as `--category`, `--tool`, `--risky`,
  `--include-active-worktrees`, `--interactive`, and `--force` keep the classic
  cleanup route unless `--guide` is explicit.
- `--root` only narrows scan scope; it does not disable default guided routing.
- `--no-guide` disables the default guided route and keeps the classic audit.
- `--guide` explicitly forces guided worktree cleanup for every tool's active
  worktrees. Admission, registered activity evidence, and automatic
  recommendation stay separate. Every tool's active units can enter review. A
  registered session-activity reader exists only for Codex; any other tool is
  `not-registered` with reason `activity_source_not_registered`. A missing
  reader is not a hard lock. A unit with no registered reader is reviewable and
  never recommended. A registered reader that failed remains a hard lock. The
  hard locks in the policy contract below are unchanged and apply to every
  admitted tool.
- Non-dry-run `--json` always uses the classic route; `--guide` is rejected
  before scan or mutation, while dry-run JSON can use the deterministic guided
  plan.
- `recommended` rows start selected. `reviewable` rows are soft-policy holds and
  may be toggled. `locked` rows remain visible and cannot be selected.
- Guided review owns active worktree rows for every admitted tool; when classic
  candidates also exist, one unified review exposes every category together.
  Blank input or non-TTY EOF accepts the current selection and continues; `q`
  aborts the whole cleanup flow.
- In deletion mode, declining or failing to provide the guided final
  confirmation aborts the whole command before classic targets can execute.
- Dry-run target normalization treats selected guided cleanup units as parents,
  so nested classic candidates are reported as covered evidence and never
  double-counted.
- The planner must fail closed when git safety evidence, or a registered
  activity reader that exists and failed, is
  unavailable or unsafe.
- Guided review requires an incremental session-store Refresh even within the
  activity cache's 15-minute freshness window. Unchanged session file records
  (same path, mtime, size) are reused; scan notices retain the cheap cached path.
  Review-time member session activity timestamps and availability, scanner fallback
  rows, and the activity lock policy stay attached to each prepared target.
  Refresh runs before the member loop, before each member removal and before
  the owner removal, re-deriving unit and member activity with the same lookup
  and lock rules.
  Newer session activity for any member, including an append to an existing
  session after review (even outside the recent window or below
  another member's timestamp), a current recent-activity lock, or unavailable
  activity evidence, including Orca aggregation, refuses mutation with
  `activity_evidence_changed`. Human output explains why the worktree was kept;
  guided `--receipt-file` receipts preserve the reason code. Guided execution
  is unavailable with `--json`, and JSON plans never contain this refusal code.
  No new public field or setting is introduced; `schema_version` stays 1.
  Classic, non-worktree, and
  orphaned-worktree paths are unchanged.
- Codex activity uses metadata only: session metadata, working-directory paths,
  timestamps, and session file metadata. A session's activity time is the later
  of its first `session_meta` start timestamp and its file modification time;
  resumed and long-running sessions append in place. Worktree, member, and
  project aggregates, the recent-activity lock, the minimum idle age,
  per-repository retention order, and the guided barrier all use this
  activity time. The cached start timestamp remains the start time.
  The shared bounded first-record reader
  must not read conversation bodies. Primary and additional Codex homes supply
  session roots; home identity is part of activity/cache keys, so reused
  worktree or project IDs in different homes cannot share evidence. A failed
  home source locks its associated units without disabling healthy sources.
  Session records from every resolved Codex home recognize
  `$HOME/orca/workspaces/<repo>/<worktree>`; a nested session cwd locks that
  whole worktree. Orca workspace activity takes the newest session across all
  resolved homes, requiring complete coverage of every home. Orca's multi-tool
  containers retain `tool=unknown`, but guided review locks them with
  `recent_activity` for a recent Codex session, or `activity_evidence_unavailable`
  when any required home is unavailable or unqueried. For both native Codex
  and Orca worktrees, a home needs a readable `sessions/` directory, and each
  canonical session root's parent must equal the canonical home. At Refresh
  and again at lookup, both `sessions/` and `archived_sessions/` are checked
  with `Lstat`: only a missing archive (`ErrNotExist`) is allowed; `sessions/`
  must exist. A real directory is accepted. A symlink is accepted only when
  `Stat` succeeds with a directory and its canonical parent is the home.
  Dangling symlinks, non-directories, `ModeIrregular` stores (Windows junctions,
  mount points, or other reparse points), and all other `Lstat`/`Stat` errors
  keep the unavailable-evidence lock. Archive-only homes and split roots also
  keep that lock. A symlink of the
  whole home preserves activity when its roots and session CWDs resolve to
  that same canonical home. A Windows junction or other `ModeIrregular` home
  keeps the unavailable-evidence lock; it cannot prove no matching activity
  from junction-target CWDs. On Windows the same lock applies when the home's
  final path (`GetFinalPathNameByHandle`) differs from its canonical path, so
  a junction, mount point, or subst drive in an ancestor cannot look like a
  readable store with no activity. A final-path lookup failure stays
  unavailable. The check runs at refresh and again at lookup, so a cached
  available home cannot bypass it. Only Orca aggregation treats proven absence of
  the unconfigured default `$HOME/.codex` as zero activity: `CODEX_HOME` is
  empty, the home is not explicitly listed in `AIBRIS_CODEX_HOMES`, and either
  the home is absent or it is a real non-symlink directory with both `sessions/`
  and `archived_sessions/` absent, all proven with `Lstat`. A configured missing
  home, dangling or symlinked home, archive-only home, or any I/O failure stays
  unavailable. Native worktrees never use this absence exception. Cached
  absence is rechecked at lookup so configuration or store changes fail closed.
  Activity cache schema 7 rejects and rebuilds earlier caches; public JSON
  output and reason codes are unchanged. Active Orca worktrees keep the lock
  when the Orca home is not discovered (including non-macOS platforms or missing,
  invalid, or unavailable layout).
- Git safety protects current working directories, dirty or untracked members,
  unreadable evidence, and detached HEADs not reachable from named refs.
  Missing or gone upstream is explanatory metadata, not a lock. An attached
  local branch remains recoverable without an upstream.
- Pressing Enter renders the existing dry-run target plan for selected rows.
- Real deletion still requires confirmation unless `--force` is explicitly set;
  `--dry-run` never deletes.

Guided cleanup unit and policy contract:

- One canonical target path is one physical cleanup unit, counted and removed
  once. Every direct or one-level nested `.git` member is inspected; any hard
  failure locks the entire unit.
- Canonical, symlink-resolved Git common-dir is repository identity. Display
  project names do not control retention, and a multi-repository unit is
  retained when any member repository retains it.
- Member activity is the maximum trusted timestamp from matching Codex session
  metadata, per-worktree HEAD reflog, and scanner metadata fallback. The
  reflog and scanner sources are tool-independent, so every worktree carries a
  usable activity timestamp.
- A registered activity reader exists only for Codex. For any other tool the
  unit reports `not-registered`, which is distinct from an outage: there is no
  reader to fail. A missing reader is not a hard lock; a registered reader
  that failed still is.
- Policy order is hard lock, recent-three repository retention, minimum idle
  age, minimum size, no registered activity source, default-branch uniqueness
  demotion, then recommendation.
- Hard locks are: current working directory containment; dirty or untracked
  members; unavailable Git evidence; a failed registered activity reader;
  detached HEAD not reachable from a named local or remote ref; and activity
  within 6 hours. The 6-hour window applies to every tool.
- A unit whose tool has no registered activity reader is reviewable with
  reason `activity_source_not_registered`, never recommended: Git evidence can
  carry a review row, but idleness resting on reflog and scanner mtime alone
  does not justify an automatic recommendation.
- After those holds, a unit is reviewable rather than recommended when any
  member still has unique content versus local `refs/remotes/origin/HEAD`
  (`unique_commits_not_in_default`) or the uniqueness probe is unknown
  (`merge_evidence_unknown`). The probe never fetches, never guesses
  `main`/`master`, never calls GitHub, and never hard-locks recoverability.
  Ancestor of that default commit, or `git merge-tree --write-tree` tree
  equality with it, counts as merged; `git cherry` is not the detector.
  All-merged units do not change class. Scan `active` remains gitdir liveness.
- The three most recent units per canonical repository are reviewable. Ranking
  includes locked units and is deterministic by activity then stable unit key.
- The guided minimum idle age defaults to 3 days and the recommendation size to
  256 MB. Younger or smaller safe units are reviewable.
- Explicit `--age` and prompt age controls change only minimum idle age. They do
  not alter the 6-hour lock or recent-three ranking. User selection overrides
  survive replanning while a row remains selectable.

Git-aware active execution contract:

- Capture repository identity, HEAD, refs, and member set before confirmation;
  rebuild and compare them immediately before mutation.
- Preflight every member before removing any member. A changed HEAD, new or
  missing member, dirty state, CWD containment, or lost recoverability aborts
  the whole unit before mutation.
- Remove each active member with `git --git-dir=<common-dir> worktree remove
  <path>`, without `--force`. Never fall back to raw recursive deletion when
  this command fails.
- After removal, verify the member path and parent worktree metadata are gone,
  attached branch refs still resolve to the captured OID, and a captured named
  ref still reaches a detached HEAD.
- For a partial multi-member failure, stop, preserve the remaining container,
  identify each removed and remaining member, and credit no bytes unless the
  physical unit is gone.

Cross-category containment uses the same physical-component contract:

- Build deterministic canonical containment components, but retain the raw
  executable path selected before canonicalization as the mutation target.
- Assign one outermost executable owner to each component. Exact-path aliases
  and nested discoveries retain category, tool, classification, policy reason,
  and overlap reason as logical evidence; only the owner contributes bytes.
- Selection precedence is `locked > selected > reviewable`, and toggling any
  selectable logical row toggles its physical owner.
- A `live` or `undetermined` agent-state ancestor, descendant, or exact overlap
  shields the complete component. A generic outer owner containing orphaned
  agent state inherits every child revalidation obligation.
- Revalidation is atomic at the component boundary. Missing revalidators,
  errors, cancellation, classification drift, or one blocked child preserve
  the complete component and credit zero bytes. Completed obligations keep
  their outcomes; remaining obligations are `not-attempted`.

### FR4 - AI-guided Skill Workflow

`skills/aibris/SKILL.md` defines the intended AI-assisted cleanup flow:

1. Run `aibris scan --json`.
2. Summarize by project, category, size, and age.
3. For an unscoped active worktree cleanup of any tool, use the separate
   no-selector guided branch: preview with `aibris clean --dry-run`, ask again,
   and execute with `aibris clean` only after the user approves the guided
   selection. `--include-active-worktrees` is the classic opt-in and keeps the
   classic route unless `--guide` is also set.
4. For ordinary cleanup groups, ask the user which groups to remove.
5. For a scoped cleanup, build the command from every approved `--category`,
   `--tool`, repeatable `--root`, and `--age` value and every applicable routing
   or safety flag.
6. Run that exact scoped command with `--dry-run` appended.
7. Ask for confirmation again.
8. Run the exact same scoped command after explicit approval, removing only
   `--dry-run`. Never replace it with plain `aibris clean`.

## Output Streams and Diagnostics

aibris writes output with Go's `fmt` and `os.Stdout`/`os.Stderr`; it has no
logging framework and no log-level flag or environment variable. Some
diagnostics use literal prefixes such as `error:`, `warning:`,
`scan:<tool>:`, and the classic low-age `Warning: --age ...` line. There is no
log file, log format, or runtime level setting. Environment variables such as
`CODEX_HOME`, `AIBRIS_CODEX_HOMES`, `GOCACHE`, `GOENV`, `XDG_CONFIG_HOME`, and
`UV_CACHE_DIR` select stores, caches, or ignore configuration. None configures
logging.

### Stream ownership

- **stdout** carries the requested result. For human `scan`, that is the
  `scan` header, summary, category breakdown, largest items, and `next`
  suggestions. For `scan --json`, it is exactly one JSON document. For human
  `clean`, it includes scan cache notices (`using last scan from ... ago` or
  `scanning again: ...`), the cleanup audit, review, target plan, prompts, receipts,
  per-item `running`/`removing`/`removed`/`cleaned`/`failed` execution
  progress, and worktree member progress. `clean --strip` plans and reports and
  APFS snapshot output are also stdout. For `clean --dry-run --json` and
  `clean --json`, stdout is only the versioned `clean_plan` or `clean_receipt`
  document.
- **stderr** carries diagnostics: usage and validation errors, fatal scan and
  cleanup errors (`error: ...`, `error during cleanup: ...`), warnings
  (`warning: ...` and the low-age `Warning: --age ...` line), rejected
  `--protect-path` diagnostics, scanner provider failures, and human scan
  progress. The human `scan` report also repeats partial-scan provider errors
  inside its stdout summary, and `provider_errors` appears in JSON; stderr is
  still where scanner diagnostics are written.

### Human and JSON modes

- Human `scan` and `clean` write human text to stdout. Human `scan` progress
  writes to stderr; human `clean` cleanup-execution progress writes to stdout,
  while diagnostics go to stderr. Human-oriented formatting is not a
  compatibility surface (see [COMPATIBILITY.md](COMPATIBILITY.md)).
- `scan --json` writes one JSON document to stdout for complete or partial
  inventories. It attaches no progress callback, so interactive scan progress
  and the non-interactive
  `error: scanning ...` line are absent. Scanner diagnostics still go to
  stderr: a successful scan normally has empty stderr, while an uncovered
  Codex-home warning (`warning: Codex home is outside --root; not widening scan
  scope`) or a partial provider failure (`scan:<tool>:<error>`) appears there.
  Recoverable provider failures yield a partial inventory and exit status 1.
  Fatal root validation errors, cancellation, or deadline expiry can end
  `scan` without a JSON document or human summary.
- `clean --json` strips human output from its result surfaces: its implicit
  scan runs without scan progress and discards provider error lines, and
  execution uses discarding output writers. Its stdout is only the JSON plan
  or receipt. After flag parsing, fatal errors that prevent the JSON handler
  from emitting a document appear as `error: ...` lines on stderr. The handler
  redacts paths from these errors except that
  `--receipt-file` preparation errors are forwarded verbatim and can contain
  paths. Cobra/pflag parsing errors use `Error:` and can echo paths from
  invalid flag values. Operator diagnostics such as rejected `--protect-path`
  entries and an uncovered Codex-home warning can still appear on stderr, and
  an `--receipt-file` write failure is reported there after the receipt
  document was emitted. If execution returns an error or the receipt status
  is not `succeeded`, `clean --json` prints
  `error: cleanup execution did not succeed` to stderr after writing the
  receipt and exits with status 1.
  Stable JSON success, redaction, and receipt contracts
  remain in [JSON_SCHEMA.md](JSON_SCHEMA.md).

### Scanner diagnostic formats

Debris provider failures use two distinct line formats (retention provider
failures are collected separately and shown through the retention report
instead):

- `scan:<tool>:<error>` is written by the scanner aggregator for every failed
  provider (`internal/scanner/scanner_aggregate.go`). `<tool>` is the
  provider's `Name()`, for example `scan:codex:permission denied`. In human
  scans with partial results, recoverable failures also appear in the summary as
  `<tool> failed: <error>`; with `--diagnostics`, the experimental diagnostics
  section and JSON `diagnostics` array record aggregate timing and error data.
- `error: scanning <label>: <error>` is written by non-interactive scan
  progress (`cmd/scan_progress.go`) for a `ScanProgressError` event. `<label>`
  is the provider name except that the worktree provider's `Name()` is `codex`
  while its progress label is `worktree`, so the line is
  `error: scanning worktree: <error>`. Interactive terminals render the
  spinner instead and do not print this line. Because progress is enabled for
  human `scan` and human `clean` live scans, a failed provider on a
  non-interactive stderr stream can produce both lines:
  `scan:<tool>:<error>` and `error: scanning <label>: <error>`. `scan --json`
  and the quiet `clean --json` scan attach no progress handler.

Progress stream differences:

- Human `scan` progress goes to stderr. When interactive detection treats
  stderr as a terminal, `cmd/scan_progress.go` renders a single-line spinner
  and a final `scanned` summary; the detection checks for a character device,
  so it is approximate and can include non-TTY character devices. When stderr
  is not interactive, only provider failure lines (`error: scanning ...`) are
  written.
- Human `clean` live scans use the same stderr progress printer. Cleanup
  execution progress (`running ...`, `removing ...`, `removed: ...`,
  `cleaned: ...`, `failed: ...`, and `removing`/`removed worktree member`
  lines) writes to stdout instead, while per-item execution errors
  (`error: ...`) and command-fallback warnings (`warning: cleanup command ...
  not found; falling back to path removal ...`) go to stderr. `clean --strip`
  prints its `stripping ...` progress and strip report to stdout, with failure
  diagnostics also reported on stderr.
- JSON modes never mix progress with the document: `scan --json` has no
  progress handler, and `clean --json` runs its implicit scan and execution
  quiet with stdout reserved for the single JSON document.

## Supported Categories

| Category | Default clean | Tools | Default locations |
| ---------- | --------------- | ------- | ------------------- |
| `worktree` | orphaned only | `codex`, `claude`, `unknown` | Finite exact registry plus depth-4 convention fallback for directories named `worktrees`, `worktree`, `worktree-*`, `worktrees-*`, `*-worktree`, or `*-worktrees`; after a valid linked member is found, sibling checkouts under scan roots are added from that repo's `.git/worktrees/*/gitdir` files; units are validated at direct or one-level nested `.git` markers, and at two-level `<owner>/<leaf>/<checkout>/.git` only inside a registered container |
| `node_modules` | yes | `node_modules` | `$HOME/**/node_modules`, with noisy system/media/cache directories pruned |
| `build-cache` | yes | `build-cache` | process `$GOCACHE`, else `go env -w` file, else `UserCacheDir/go-build` (Linux `~/.cache/go-build`, Darwin `~/Library/Caches/go-build`, Windows `%LocalAppData%\go-build`); all Go cache paths require the Go-only top-level layout; a configured GOCACHE also requires the regular Go README signature, existence, and containment under requested roots; `~/.gradle/caches`, `~/.npm/_cacache`, `~/.npm/_npx`, `~/.cargo/registry`, `~/Library/Caches/Xcode`, `~/Library/Developer/Xcode/DerivedData`, `~/Library/Caches/Homebrew`, `~/Library/Caches/CocoaPods`, `~/.dartServer` |
| `other-cache` | yes | `pip-cache` | `~/.cache/pip`, `~/.cache/uv` |
| `agent-state` | proof-classified orphaned only; default selection waits for `--agent-state-grace` | `claude`, `cursor`, `grok` | recorded-cwd project stores and Grok session stores; `live` and `undetermined` entries are protected; classic `--age` does not apply. Locations are in [CATEGORY.md](CATEGORY.md#categories). |
| `ai-logs` | no, requires `--risky` | `ai-logs`, `windsurf` | known Codex, Claude, and Windsurf log/cache locations |

For an `ai-logs` directory (Codex `archived_sessions`, Claude `file-history`,
and each Windsurf project directory), `item.ModTime` is the newest modification
in the tree and `item.PathModTime` is the directory's own mtime. `--age` and
the pre-mutation check follow that tree, so a write to an existing nested file
keeps the directory. Standalone log files keep the file's own mtime and leave
`PathModTime` unset.

The installed/regenerable/protected store-nature terms used to plan issue #142
are not supported categories, agent-state classifications, JSON fields, or CLI
selectors. Installed stores receive no provider; Codex tmp remains a future
default-clean child-unit candidate subject to ownership and
active-use/TOCTOU proof; and generated images, Codex SQLite, and Cursor AI
tracking remain protected from default clean and `--risky` alone.
Protected-provider retention semantics are frozen in
`docs/PROTECTED_RETENTION.md`. The shipped surface is the read-only `codex-sessions`
inventory (top-level `retention` JSON object); the selector, manifest, planner,
and executor remain parked and unshipped. In particular, no retention-only row
changes #138 proof-based orphan eligibility or outranks #151 overlap hard locks.

## Worktree Health

`WorktreeAdapter` detects linked Git metadata health by reading `.git` files:

| Status | Meaning |
| -------- | --------- |
| `active` | `.git` points to an existing gitdir. This means linked, not recently used. |
| `orphaned` | `.git` exists and local absence of the referenced gitdir is proven by the same volume-safe proof used for agent-state recorded cwd. |
| `plain-dir` | No valid worktree metadata was found, a required marker was missing or invalid, or gitdir absence could not be locally verified (for example a disconnected volume). Review-only and never cleanable. |

Classic cleanup excludes `active` worktrees unless `--include-active-worktrees`
is set. `orphaned` worktrees remain eligible when age/category/tool filters
match. `plain-dir`, empty, and unknown statuses remain review-only regardless
of age, `--risky`, or active-worktree opt-in. Default and explicit guided
review already admit every tool's active units. Recommendation still requires
the cleanup-unit policy; admission does not recommend a row, and neither route
skips a hard lock or the deletion gate.

Worktree discovery combines two bounded mechanisms. A finite exact registry
looks up the resolved Codex home's `worktrees` container (`$CODEX_HOME`,
default `$HOME/.codex`, plus any `$AIBRIS_CODEX_HOMES` entries and the verified
Orca macOS home described below),
`$HOME/.relay/worktrees`,
`$HOME/.gstack/worktrees`, `$HOME/.config/superpowers/worktrees`, and each
immediate repository directory `$HOME/orca/workspaces/<repo>` when each
container is within a requested normalized root. A default `$HOME` scan still
covers a Codex home outside `$HOME`. Explicit `--root` is a hard boundary:
uncovered Codex homes are not appended, and one diagnostic is emitted instead:
`Codex home is outside --root; not widening scan scope`. This applies to both
configured and auto-discovered homes.
Registered paths are not
discovered by recursively opening hidden owners, and symlink escapes do not
produce cleanable rows. Superpowers rows are attributed as
`source=superpowers`, `tool=unknown`. Orca rows use `source=orca`,
`tool=unknown`. Orca registration reads only the immediate workspace children;
symlinks, non-directories, and children with their own `.git` are not containers.
Skipped workspace and repository symlink targets are blocked from convention
fallback, following the same alias rule as other registered containers.
Each `<repo>/<worktree>` is its own mutation owner, even when its siblings have
different Git health. Unreadable selected workspace directories produce
provider errors, as do unreadable registered containers. The workspace root,
its repository containers, and their ancestors cannot be deleted as targets.

On macOS only, Codex-home resolution automatically adds
`$HOME/Library/Application Support/orca/codex-runtime-home/home` after the
environment-configured homes. A configured path or alias of the same physical
home is kept in its existing position and is not added again. Its layout must contain a regular
non-symlink `config.toml` and a non-symlink `sessions/` directory; missing,
unavailable, or mismatched layout is ignored without errors. Neither config
contents nor `auth.json` are read for discovery. Like an explicit extra home,
it supplies `<home>/worktrees`, Codex activity, read-only sessions retention,
and `ai-logs` (`logs_2.sqlite`, `archived_sessions/`, still `--risky` only).
The home, its `worktrees` and `sessions` stores, and their ancestors are
protected by the deletion gate. No Orca settings or custom `workspaceDir` are
read, and no other platform's Codex home is inferred.

The convention fallback still allows hidden owners containing worktree roots,
for example `$HOME/.some-tool/worktrees` or
`$HOME/project/.some-tool/worktrees`, and project-local suffix containers such
as `$HOME/workspace/proj-manager-worktrees`. The path-derived `source` field
records that owner as `.some-tool`, or `project-local` for plain project-local
`worktrees` / `*-worktrees` directories.

Linked-sibling expansion is not a second filesystem crawler. It starts only
from already-inventoried `active`/`orphaned` members, reads that repository's
`.git/worktrees/*/gitdir` files, and adds existing sibling checkouts that stay
inside the requested scan roots and whose `.git` pointer resolves back to that
same admin entry. The primary checkout (a `.git` directory), missing or
prunable paths, stale admin entries whose checkout now belongs to another
repository, paths outside `--root` / `$HOME`, and members of an
already-visited owner are skipped so mixed-marker `plain-dir` fail-close is
preserved. Sibling rows may carry reason `linked sibling of a discovered
worktree`. The CLI does not call GitHub and does not walk every git repository
under `$HOME`.

Full-home discovery is bounded: aibris checks immediate hidden owners and
project-local containers to `maxWorktreeContainerDepth=4` from each scan root.
Hidden owners are terminal except for immediate convention children. It does
not recursively traverse every descendant looking for arbitrarily deep
worktree owners.

Within every discovered container, one outer entry is one physical mutation
owner. Convention fallback inspects only `<entry>/.git` and
`<entry>/<project>/.git`. Registered containers also inspect
`<entry>/<leaf>/<checkout>/.git`. Multiple valid nested members produce
logical rows sharing the outer owner path. If any candidate marker is
missing, a directory, empty, or malformed, the owner produces one explicit
`plain-dir` row and no valid sibling can be executed. Empty leftover members
(no directory entries) are not invalid markers. Registered sidecar names are
a finite exact registry; the current name is `.orca-worktree-trash`. Sidecars
are skipped during member classification even when occupied, so they cannot
fail-close a valid owner. Metadata I/O failures
instead make the provider scan partial. A syntactically valid marker whose
referenced gitdir is missing is `orphaned` only when local absence is proven;
unverified absence (for example a disconnected external volume) makes the unit
review-only `plain-dir` with a gitdir reason. An error during verification
makes the provider scan partial. Traversal never walks the
whole `$HOME` or hidden owners unbounded.

## Scan Roots

Default scan roots are equivalent to resolved `$HOME`. `--root` narrows scan
scope, may be repeated, and never silently widens to uncovered Codex homes:

```bash
aibris scan --root ~/.codex --root ~/path/to/project
```

Roots are expanded, symlink-resolved, rejected when they escape `$HOME`, sorted,
deduplicated, and collapsed when one root is nested inside another.

## Safety Requirements

- Destructive deletion must reject relative paths.
- Destructive deletion must reject paths outside `$HOME`.
- Destructive deletion must pass cleanup safety validation. The central gate
  protects each configured location's lexical name, resolved destination, and
  enclosing deletion owners. Symlinks and Windows junctions do not remove that
  protection; ordinary children remain eligible under their existing policy.
  Existing protected paths and their ancestors are also compared by filesystem
  identity, preserving protection across equivalent Unicode spellings without
  conflating names that the filesystem treats as distinct.
  Missing paths retain lexical protection, including the intended destination
  of a dangling link. Unreadable, cyclic, or otherwise unresolved protection
  evidence refuses deletion. Each removal route, including Git worktree
  commands, refreshes the gate immediately before mutation.
- Worktree deletion may also pass scanner-validated worktree safety: the target
  must resolve under `$HOME`, avoid symlink escape, and carry active/orphaned
  Git worktree metadata from scanning.
- `plain-dir`, empty, and unknown worktree statuses must fail closed in classic
  filtering, guided recommendations, audit reasons, and cleanup path safety.
- `node_modules` discovered under valid home-scoped scan roots must remain
  eligible for cleanup safety checks.
- Risky categories must be excluded unless `--risky` is set.
- Classic cleanup must exclude active worktrees unless
  `--include-active-worktrees` is set. Guided review of every tool's active
  units still requires the cleanup-unit hard locks. Selecting a row in guided
  review does not require `--include-active-worktrees`, and neither route skips
  a hard lock or any other safety check.
- Active worktree execution must preserve branch refs, revalidate the full
  member set, use non-forced Git worktree removal, and fail closed without raw
  path fallback.
- `--force` must only skip final confirmation; it must not unlock rows or become
  Git's force option.
- Command-backed cleanup must use argv-only execution and context cancellation.
- `--dry-run` must never delete.
- `clean` must ask for confirmation unless `--force` or `--interactive` is set.
- All prompts in one `clean` run share one stdin line reader, including guided
  and unified review, final and per-item confirmation, JSON, strip, and APFS
  routes. Piped answers are consumed in order without losing buffered lines
  between prompts. TTY rendering is unchanged, and each prompt still treats EOF
  as before. EOF is sticky for the run: once stdin ends (for example Ctrl-D
  at a review prompt), every later prompt also sees EOF, so a final
  confirmation receives no answer and nothing is deleted.
  SIGINT, SIGTERM, or context cancellation returns promptly and stops the run.
  A cancelled reader permanently refuses further reads, including with a new
  context. A generic blocking input read may last until input, EOF, a read error,
  or process exit, but cannot compete with a later prompt in that run.
- Context cancellation must be checked during scans and directory walks.
- Adapter failures must not silently abort unrelated providers. A usable
  partial scan must identify failed providers in human and JSON output, emit
  the retained result, and exit with status 1.
- Partial scans must not be cached or accepted as cleanup prerequisites.
  Cancellation remains a hard failure with no usable partial result.

## Architecture

```
main.go       -> cmd.Execute()
cmd/          -> Cobra commands and CLI I/O
internal/
  adapter/    -> DebrisProvider implementations
  scanner/    -> bounded-parallel provider orchestration and aggregation
  scancache/     -> last-scan snapshot persistence and path identity
  codexactivity/ -> Codex session-activity index and cache
  apfs/          -> local APFS snapshot list/thin via tmutil
  worktree/      -> worktree units, policy, git evidence, activity enrichment, cleanup-safety inspection
  cleaner/    -> filtering, dry-run output, safe deletion
  types/      -> shared data model
test/         -> black-box CLI, install, docs, and Homebrew script tests
skills/
  aibris/     -> AI-guided cleanup workflow
```

### Provider Contract

Each adapter implements:

```go
type DebrisProvider interface {
 Name() types.Tool
 Category() types.Category
 Scan(ctx context.Context, opts types.ScanOptions) ([]types.DebrisInfo, error)
}
```

Adapter rules:

- Use kebab-case lowercase tool names.
- Register each concrete provider only in `internal/adapter/providers.go`; that
  registry also derives the last-scan provider-membership identity.
- Respect `context.Context` cancellation.
- Use `estimateDirSize(ctx, path)` for reported size.
- Use `detectProjectName(path)` when project inference applies.
- Return `nil, nil` when default paths do not exist.
- Add focused tests for new discovery logic.

## Verification

Before release:

```bash
make check
make test
make build
make dist
```

For `v*` tag events, the release workflow calls the same CI workflow used by
main pushes and pull requests, passing the event's immutable commit SHA. Every
verification and release checkout explicitly uses that SHA. Required Linux,
macOS, Windows safety, and cross-build jobs must all succeed before GoReleaser
can create a draft. Failure, cancellation, or skipped verification blocks
publication; an earlier green run or a different SHA cannot authorize it.

Publication remains draft → artifact attestation → public GitHub Release →
Homebrew tap update → macOS pour verification. Attestation or publication
failure stops the later steps and preserves the draft when it has not yet been
made public. Action references are pinned to full commit SHAs with version
comments for Dependabot; GoReleaser and syft use exact release versions. Local
YAML graph contracts and stub publication fixtures verify these dependencies
and ordering without creating a tag, release, or tap commit. Native runner
behavior still requires GitHub Actions; local contracts are not a claim that
Windows or PowerShell has executed successfully.
