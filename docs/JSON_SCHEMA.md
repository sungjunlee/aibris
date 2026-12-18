# aibris JSON Output Schema

`aibris scan --json` outputs the following JSON structure. The output is
versioned; the top-level `schema_version` tells consumers which contract to
branch on.

## Versioning

- `schema_version` is `1` today. Consumers must treat an unknown (newer)
  `schema_version` as unsupported and stop rather than assume the shape.
- JSON compatibility and migration rules are defined by the
  [0.x compatibility and deprecation policy](COMPATIBILITY.md).
- The canonical all-debris array is `items`; it represents every debris
  category.
- The historical field name `worktrees` is retained as a **0.x compatibility
  alias** and mirrors `items` exactly. It exists so existing 0.x consumers do
  not break and is retained throughout 0.x. New consumers should read `items`.

The installed/regenerable/protected terms used by the issue #142 planning
taxonomy are not JSON fields or values. They do not extend `category` or
`classification`. This document describes only the shipped schema.

`aibris clean --dry-run --json` ships a separate versioned `clean_plan`
document. Non-dry-run `aibris clean --json` executes the plan built in the
current process and emits one versioned `clean_receipt` document. Plans and
receipts are not accepted as external execution inputs; there is no replay
command or persistent receipt store.

Phase-1 cleanup fails closed before encoding a `clean_plan` when the scan is
partial. Consequently, every emitted `clean_plan` has `evidence.complete: true`;
the partial-scan JSON described above applies to `scan --json`, not to a
cleanup plan.

The protected-content retention surface is frozen in
[PROTECTED_RETENTION.md](PROTECTED_RETENTION.md). It ships as an additive
read-only top-level `retention` object (see below) and is never an aggregate
rows disguised inside the historical `worktrees` array.

A complete scan keeps the established successful JSON shape below. If one or
more providers fail while other results remain usable, the command adds
`"partial": true` and a `provider_errors` array, prints the JSON document, and
exits with status 1. Consumers must treat the absence of `partial` as complete
and must not use a partial inventory as cleanup authorization.

## Top-level structure

```json
{
  "schema_version": 1,
  "items": [
    {
      "tool": "codex",
      "category": "worktree",
      "id": "abc123",
      "project": "my-project",
      "source": ".codex",
      "path": "/Users/user/.codex/worktrees/abc123",
      "size": 102400,
      "mod_time": "2026-05-25T12:00:00Z",
      "status": "orphaned",
      "risk": "low",
      "reason": "orphaned worktree; parent repo metadata missing",
      "cleanup_kind": "remove-path",
      "cleanup_command": [],
      "physical_target_id": "target-1"
    }
  ],
  "worktrees": [
    {
      "tool": "codex",
      "category": "worktree",
      "id": "abc123",
      "project": "my-project",
      "source": ".codex",
      "path": "/Users/user/.codex/worktrees/abc123",
      "size": 102400,
      "mod_time": "2026-05-25T12:00:00Z",
      "status": "orphaned",
      "risk": "low",
      "reason": "orphaned worktree; parent repo metadata missing",
      "cleanup_kind": "remove-path",
      "cleanup_command": [],
      "physical_target_id": "target-1"
    }
  ],
  "summary": {
    "total_count": 42,
    "total_size": 52428800,
    "physical_unit_count": 40,
    "physical_total_bytes": 50331648,
    "by_category": {
      "worktree": { "count": 10, "size": 10240000, "physical_unit_count": 8, "physical_total_bytes": 8192000 },
      "node_modules": { "count": 5, "size": 20971520, "physical_unit_count": 5, "physical_total_bytes": 20971520 }
    },
    "by_tool": {
      "codex": { "count": 8, "size": 8192000, "physical_unit_count": 6, "physical_total_bytes": 6144000 },
      "claude": { "count": 2, "size": 2048000, "physical_unit_count": 2, "physical_total_bytes": 2048000 }
    }
  }
}
```

Partial scans add only these top-level fields:

```json
{
  "partial": true,
  "provider_errors": [
    {
      "tool": "codex",
      "message": "permission denied"
    }
  ]
}
```

Each provider error contains the failed provider name and its related error
message. Unrelated successful providers still contribute items and summary
counts. Cancellation is a hard failure: it does not emit a usable partial
result.

The top-level `retention` object is present on every scan:

```json
{
  "retention": {
    "buckets": [
      {
        "store_id": "codex-sessions",
        "bucket_id": "2026-07",
        "unit_count": 12,
        "member_count": 12,
        "apparent_bytes": 1048576,
        "orphaned_count": 3,
        "orphaned_bytes": 262144
      }
    ],
    "partial": false,
    "provider_errors": []
  }
}
```

`retention` is a non-authorizing read-only projection: its values never enter
`summary`, `total_count`, `total_size`, `physical_unit_count`, or
`physical_total_bytes`, never create cleanup candidates, and
a retention-local partial state (`retention.partial: true`) does not set the
top-level `partial` flag or change the exit status.

The optional top-level `volume` object reports host-volume pressure for the
volume that contains `$HOME` (the default scan roots). It is omitted when
volume inspection is unavailable (including Windows). Existing summary fields
keep their meaning and still count every evidence row. `debris_bytes` is only the
physical debris that sits on that volume; `other_volume_debris_bytes` is the rest.
Nested worktree members that share one outer owner contribute once to volume
debris, matching `summary.physical_total_bytes`.

```json
{
  "volume": {
    "role": "home",
    "fs_type": "apfs",
    "id": "apfs-a1b2c3d4",
    "total_bytes": 500000000000,
    "used_bytes": 475000000000,
    "available_bytes": 25000000000,
    "used_percent": 95.0,
    "band": "critical",
    "debris_bytes": 30000000000,
    "other_volume_debris_bytes": 2000000000,
    "local_apfs_snapshots": 2,
    "snapshot_thinning_recommended": true
  }
}
```

`id` is filesystem type plus a hashed device token. It is not a mount path and
must not include a username. Bands are `ok` (used &lt; 85%), `low` (85–95%),
and `critical` (≥ 95%). Volume pressure never deletes anything.

On Darwin, `local_apfs_snapshots` and `snapshot_thinning_recommended: true`
appear together only when the home-volume band is `low` or `critical` and at
least one local APFS snapshot exists. The count means those snapshots will hold
blocks freed by cleanup until they are thinned; the matching opt-in command is
`aibris clean --apfs-snapshots`. The fields are omitted when the volume is not
under pressure, no snapshots exist, snapshot listing fails, or the platform is
not Darwin. No snapshot identifier, timestamp, mount path, or username is
included. These fields are additive and do not change `schema_version: 1`.

## Fields

### `schema_version`

| Field | Type | Description |
|-------|------|-------------|
| `schema_version` | integer | Top-level contract version. `1` today; unknown values are unsupported. |

### `items` array (canonical)

`items` is the canonical all-debris array. It contains one entry per debris
item from every category (worktrees, caches, `node_modules`, logs, agent
state). Its field set is identical to `worktrees`.

### `worktrees` array (0.x compatibility alias)

`worktrees` is the historical 0.x array name and is retained as a documented
compatibility alias. It is byte-for-byte identical to `items`. Consumers should
read `items`; the `worktrees` field is scheduled for removal after the 0.x
compatibility period.

It contains debris items from every category. Consumers should treat it as an
item list, not as a worktree-only list.

| Field | Type | Description |
| ------- | ------ | ------------- |
| `tool` | string | Tool name (`codex`, `claude`, `unknown`, `cursor`, `grok`, `windsurf`, `node_modules`, `build-cache`, `pip-cache`, `ai-logs`). Generic worktree owners may remain `unknown`. |
| `category` | string | Debris category (`worktree`, `node_modules`, `build-cache`, `other-cache`, `agent-state`, `ai-logs`). Cursor entries under `~/.cursor/projects` use `agent-state`, not `ai-logs`. |
| `id` | string | Unique identifier (hash, directory name, or cache key) |
| `project` | string | Project name if detectable, empty otherwise |
| `source` | string | Worktree source such as `.codex`, `.somename`, `project-local`, or the registered `superpowers` and `orca`; empty for non-worktree items. Superpowers and Orca rows use `tool=unknown`. Orca `<repo>/<worktree>` rows have independent owner paths. |
| `path` | string | Absolute filesystem path |
| `size` | integer | Apparent bytes: sum of non-directory entry lengths. Sparse files count logical length. Regular hardlinks count once per (device, inode) within each target when Unix `FileInfo.Sys()` exposes `syscall.Stat_t`; Windows and unavailable identity count per path. Different targets are measured independently. Root symlinks are followed; nested symlinks count their own length without following targets. Directory metadata is excluded; unreadable entries may leave a partial estimate. Not allocated blocks or guaranteed reclaimed space. |
| `mod_time` | string | Last modification time in RFC 3339 format. For `build-cache`, `other-cache`, and `agent-state` rows this is the newest mtime found anywhere in the tree, not the path's own mtime. |
| `status` | string | Worktree health (`active`, `orphaned`, `plain-dir`) or empty for non-worktree items. Only scanner-validated `active` and `orphaned` worktree rows can enter cleanup safety; `plain-dir`, empty, and unknown values are review-only. A missing gitdir is `orphaned` only when local absence is proven; unverified absence yields `plain-dir`. |
| `classification` | string | Agent-state health (`live`, `orphaned`, `undetermined`), omitted for items outside `agent-state`. Cursor project-store entries derive this from all distinct absolute `workspacePath=` values in `worker.log` that are outside `~/.cursor`; any live path wins and `orphaned` requires every usable path to be proven absent. |
| `risk` | string | Derived cleanup risk (`low`, `medium`, `high`) |
| `reason` | string | Short derived explanation for cleanup review |
| `cleanup_kind` | string | Cleanup strategy (`remove-path` or `command`) |
| `cleanup_command` | array | Inventory argv claim when `cleanup_kind` is `command`; empty for path removal. Execution re-derives argv and the pinned environment from the live catalog; inventory is not command authority. |
| `physical_target_id` | string | Document-local physical unit id (`target-1`, `target-2`, …), the same pattern as clean `physical_target_id`. Nested members under one outer owner share one id. These ids are not path hashes and are not stable across runs. |
| `strippable_bytes` | integer | Apparent bytes under the same `size` accounting in regenerable subtrees (dependency directories and platform build output) inventoried at fixed known-relative positions inside a `worktree` unit. Omitted when zero. Reported separately from `size` so protected worktrees do not read as unrecoverable; only `clean --strip` removes them, and strip eligibility never authorizes deletion. |
| `strippable_paths` | array | Absolute paths of those regenerable subtrees. Omitted when empty. |

Go cache scan/plan items use `cleanup_kind: "remove-path"` and an empty
`cleanup_command`. An existing real Go cache directory rejected by layout
still appears in scan with its measured `size` and a `reason` naming the cause.
Overrides without Go's README signature remain hidden. The diagnostic bytes
count toward scan totals; standalone cleanup reports `skipped`/`go_cache_unverified`
and excludes them from `selected_bytes`, rechecking the live catalog even for
cached rows. Existing overlap policy remains: if another provider independently
selects the same physical path, the Go row keeps `policy_decision=skipped` but
inherits `decision=selected`, and that physical target's bytes count toward
`selected_bytes`. An unreadable layout can leave a partial size estimate.
Execution refuses cached inventories carrying `go clean -cache` with `cleanup_recipe_changed`; a fresh scan is required. The public
schema stays at version 1; no fields are removed.

`risk` and `reason` are presentation fields derived from `category`, `status`,
and `classification`; they are intended for human and AI-assisted cleanup
decisions.

Worktree units support a direct `.git` marker or markers in immediate
project children. Registered containers also inspect
`<owner>/<leaf>/<checkout>/.git`. A checkout found only as a linked sibling of
an already-inventoried member may carry reason
`linked sibling of a discovered worktree`. A readable unit without valid metadata is emitted once as
`plain-dir` with an explicit `reason`. If valid and invalid immediate members
are mixed, that same one-row owner representation prevents the valid sibling
from becoming executable. Empty leftover members are not mixed markers.
Registered sidecar names (currently `.orca-worktree-trash`) are skipped even
when occupied. An I/O failure while inspecting a container or
marker is not `plain-dir`; it is a top-level partial provider error.

For Cursor `agent-state`, `project` is the final path segment of the recorded
workspace, not a decoded form of the project-store directory name. Missing,
unreadable, or unusable `worker.log` evidence produces `undetermined`.
Orphaned Cursor entries are classified from proof that every recorded workspace
is absent. The classic `--age` filter does not apply; `policy.agent_state_grace`
only gates default selection by the store's `mod_time`, which for agent-state is
the newest mtime anywhere inside the store. An entry inside that window is
`reviewable`, meaning it is not selected by default. It stays visible in the
plan as non-selected evidence, but it never enters the selection candidate set,
so it is not a toggleable row and cannot be requested through JSON execution.
Rerun with a shorter or zero `--agent-state-grace` to clean it. `live` and `undetermined` entries remain
protected.

### `summary` object

| Field | Type | Description |
| ------- | ------ | ------------- |
| `total_count` | integer | Total number of evidence-row debris items |
| `total_size` | integer | Sum of evidence-row `size` values. Nested members that share one outer owner are each counted, so this can overstate physical bytes. |
| `physical_unit_count` | integer | Number of physical mutation owners after the same alias/containment collapse clean uses (`NormalizeTargets`). N nested worktree members under one outer owner contribute 1. |
| `physical_total_bytes` | integer | Sum of those outer owners' apparent sizes, counted once each; physical means owner deduplication, not allocated or reclaimed bytes. Human scan headline and volume debris use this figure. |
| `total_strippable_bytes` | integer | Sum of `strippable_bytes` across all items. Omitted when zero. Reported separately from `total_size`; it never changes deletion totals. |
| `by_category` | object | Per-category evidence-row and physical counts and sizes |
| `by_tool` | object | Per-tool evidence-row and physical counts and sizes |

### Partial-scan fields

| Field | Type | Description |
| ----- | ---- | ----------- |
| `partial` | boolean | Present and `true` only when at least one provider failed |
| `provider_errors` | array | Failed provider names and related error messages; present only for partial scans |

### `exclusions` object

Present only when user exclusions (`--exclude` flags, the per-user
`$XDG_CONFIG_HOME/aibris/ignore` file, or repo-local `.aibris-ignore` files)
were honored or rejected:

| Field | Type | Description |
| ----- | ---- | ----------- |
| `excluded_count` | integer | Discovered items removed from `items` by honored exclusions |
| `scopes` | array | Honored exclusion patterns with their canonical path, `source` (`flag` or `ignore-file`), and the number of items each hid |
| `rejected` | array | Patterns not honored because they could not be scoped inside the approved scan roots, each with a `reason` |

Exclusions affect discovery only: excluded items are absent from `items` and
`summary`, and exclusions never add targets or broaden cleanup authorization.
An existing per-user or root ignore file that cannot be read fails the command
before JSON output instead of being treated as empty.

### `by_category` / `by_tool` entries

| Field | Type | Description |
| ----- | ---- | ----------- |
| `count` | integer | Number of evidence-row items |
| `size` | integer | Sum of evidence-row `size` values |
| `physical_unit_count` | integer | Number of physical mutation owners in this group |
| `physical_total_bytes` | integer | Sum of those physical owners' sizes, counted once each |
| `strippable_bytes` | integer | Sum of `strippable_bytes` for the items in this group. Omitted when zero. |

## Diagnostics (experimental)

**Experimental: subject to change; not yet a stable contract.** The
`diagnostics` array is opt-in via `aibris scan --diagnostics` and is omitted
entirely unless that flag is set. It is additive, so `schema_version` stays
`1`.

```json
{
  "diagnostics": [
    {
      "tool": "codex",
      "state": "done",
      "count": 3,
      "bytes": 4096,
      "duration_ms": 250
    },
    {
      "tool": "claude",
      "state": "error",
      "count": 0,
      "bytes": 0,
      "duration_ms": 40,
      "error": "permission denied"
    }
  ]
}
```

One entry is emitted per scan provider, ordered by `tool`.

| Field | Type | Description |
| ----- | ---- | ----------- |
| `tool` | string | Provider name that identifies the responsible tool |
| `state` | string | `done` when the provider succeeded, `error` when it failed |
| `count` | integer | Number of items found by the provider |
| `bytes` | integer | Total bytes found by the provider |
| `duration_ms` | integer | Provider scan duration in milliseconds |
| `error` | string | Error message; omitted when the provider succeeded |

Diagnostics carry only aggregate accounting (tool, state, count, bytes,
duration, error). They never contain file paths, item paths, or file content.

## Retention projection (read-only, shipped)

An explicit `--root` is a hard boundary for this projection too: an excluded
Codex sessions store is not added back implicitly. Default-home scans may add
all resolved Codex homes: the primary home, `$AIBRIS_CODEX_HOMES`, and the
layout-verified Orca macOS home. Canonical home aliases count once, and their
sessions merge into the existing `(store_id, bucket_id)` aggregates without
exposing home or member paths. Traversal stays inside each sessions store, skips non-regular leaves
without skipping their ordinary siblings, and never follows directory symlinks.

Orca discovery adds items and aggregate counts only; the public JSON shape and
`schema_version: 1` are unchanged. Extra-home log IDs keep the existing numeric
suffix convention. Internal scan and activity caches are revised to reject
inventories created before Orca discovery.

The top-level `retention` object is always present. It is non-additive
physical accounting: one aggregate row exists per `(store_id, bucket_id)`,
aggregate values are never summed with `summary`, and each existing physical
owner remains counted once. Aggregate rows are never executable `DebrisInfo`
rows and never authorize cleanup.

| Field | Type | Description |
| --- | --- | --- |
| `buckets` | array | One aggregate row per `(store_id, bucket_id)`, including protected open and `unknown` buckets, ordered by store ID then bucket ID. |
| `partial` | boolean | `true` when a retention store could not be fully inventoried (permission or I/O failure inside the store, or provider misconfiguration). Retention partiality does not set the top-level `partial` flag. |
| `provider_errors` | array | Path-free store-local diagnostics; present regardless of partiality. |

### `retention.buckets[]` fields

| Field | Type | Description |
| --- | --- | --- |
| `store_id` | string | Exact registered retention store ID (`codex-sessions`). |
| `bucket_id` | string | UTC month `YYYY-MM`, or visible protected `unknown`. |
| `unit_count` | integer | Bounded retention units in the bucket. |
| `member_count` | integer | Owned physical regular-file leaves in those units. |
| `apparent_bytes` | integer | Deduplicated owned `Lstat.Size` bytes; not allocated or guaranteed freed bytes. |
| `orphaned_count` | integer | Codex orphan-statistics subset (proven-absent recorded cwd); zero for stores without that contract. |
| `orphaned_bytes` | integer | Apparent bytes in the Codex orphan subset; never added to `apparent_bytes`. |

No member path, session identifier, or transcript content appears in the
projection or its diagnostics. The execution-layer selector, manifest, and
`--retention-bucket` spelling remain parked (see
[PROTECTED_RETENTION.md](PROTECTED_RETENTION.md)).

## Clean dry-run plan

### Invocation and privacy

```bash
aibris clean --no-guide --dry-run --json
aibris clean --no-guide --dry-run --json --include-paths
aibris clean --no-guide --json --force
aibris clean --no-guide --json --interactive
```

On success, `clean --json` writes exactly one JSON document to stdout. Stderr
can still carry warnings about Codex homes outside `--root` or diagnostics
for rejected `--protect-path` entries. By default, the document contains no home
directory, project label, raw path, cleanup argv, blocker/member/obligation
path, or internal canonical key. `--include-paths` opts in to explicit
`path`, `project`, and `cleanup_command` fields on logical rows and `path` on
physical targets. It never includes external command output. Owner and exact
rows that share one physical command target emit the owner's `cleanup_command`;
a leftover exact row cannot keep a different pre-pressure argv on that target.

`--include-paths` without `--json` fails. Non-dry-run `clean --json` requires
either `--force` or `--interactive`; execution always takes the classic route,
and an explicit `--guide` fails before scan or mutation. Use the
same classic selectors for preview and execution (for example,
`clean --no-guide --dry-run --json` and then
`clean --no-guide --json --force`), changing only `--dry-run`. JSON mode never
writes prompts or progress text to stdout. Dry-run guided cleanup uses the
existing deterministic defaults (recommended rows selected, reviewable rows
held, and locked rows protected). Non-dry-run JSON uses the same redaction
contract as the plan.

`--force --json` attempts the complete selected set without a confirmation
read. `--interactive --json` reads one silent line per selected physical target
in embedded `plan.physical_targets` order, using the run's shared stdin reader
so buffered piped answers survive between confirmations:
`y`/`yes` executes that target, `n`/`no` records it as non-requested
`skipped`, and invalid or missing input cancels that target and the remaining
requests. If deletion-time safety changes the selected physical-target set,
the receipt fails closed before consuming confirmation input. A confirmation is followed by the unified plan validation, and the
prepared executor repeats target identity, cached-evidence, Git, and
agent-state checks immediately before mutation. A non-cancellation error while
reading confirmation input is surfaced as `state: "failed"`,
`requested: true`, reason `confirmation_failed` instead of being collapsed into
a cancellation, and fails the run.

### Shape

The clean-plan document has this top-level shape:

```json
{
  "schema_version": 1,
  "document_type": "clean_plan",
  "mode": "dry_run",
  "paths_included": false,
  "evidence": {
    "complete": true,
    "source": "live",
    "observed_at": "2026-08-08T12:00:00Z"
  },
  "policy": {
    "minimum_age": "7d",
    "agent_state_grace": "1d",
    "categories": [],
    "tools": [],
    "risky": false,
    "include_active_worktrees": false
  },
  "totals": {
    "visible_rows": 1,
    "physical_targets": 1,
    "physical_bytes": 4096,
    "selected": 1,
    "selected_bytes": 4096,
    "reviewable": 0,
    "reviewable_bytes": 0,
    "protected": 0,
    "protected_bytes": 0,
    "skipped": 0,
    "skipped_bytes": 0
  },
  "physical_targets": [
    {
      "id": "target-1",
      "decision": "selected",
      "bytes": 4096,
      "category": "node_modules",
      "tool": "node_modules",
      "cleanup_kind": "remove-path"
    }
  ],
  "rows": [
    {
      "id": "row-1",
      "physical_target_id": "target-1",
      "relation": "owner",
      "policy_decision": "eligible",
      "decision": "selected",
      "category": "node_modules",
      "tool": "node_modules",
      "reason_codes": ["classic_eligible"]
    }
  ]
}
```

`physical_targets` is the byte-owning list. IDs are deterministic and
document-local (`target-1`, `target-2`, ...); they are not hashes or path
identifiers. Each target is one containment-normalized physical component, so
exact duplicate discoveries never add another target or another byte. A
reviewable parent and a selected/locked child remain separate action owners to
preserve cleanup safety; their `bytes` values are nevertheless containment-
disjoint. Descendant components receive their claimed size first in canonical
path order and each parent receives its remaining exclusive share. If children
consume the parent estimate, that parent deterministically has `bytes: 0` but
retains its decision and action identity. A descendant's claimed accounting is
also capped by the remaining budget of its containing owner, so nested size
estimates cannot make a containment tree exceed its outer owner budget.
`rows` is the visible logical evidence list. Rows have no size field and use
`owner`, `exact`, `nested`, or `ancestor` relations; every row references
exactly one `physical_target_id`. `ancestor` means the row's discovered path
contains the physical target owner (for example, a protected active worktree
parent containing a selected `node_modules` owner). All arrays, including empty
arrays, are emitted as `[]`.

`rows[].decision` mirrors the final decision of the referenced
`physical_target_id`; it is not a second logical-row action decision.
`policy_decision` classifies the logical row's source policy:
classic eligible rows use `eligible`, guided recommendations use
`recommended`, guided soft holds and classic agent-state idle holds use
`reviewable`, hard locks and safety protections use `protected`, and
filtered/noncandidate inventory uses
`skipped`. `reason_codes` contains stable machine-readable codes only; human
reason descriptions are not part of this contract. Additive guided
uniqueness holds use `unique_commits_not_in_default` and
`merge_evidence_unknown`; existing documented codes keep their names. Only `physical_targets` are
action rows. An `ancestor` row is evidence attached to the selected physical
owner; its ancestor path is never an additional action target. A selected
target may therefore carry protected or reviewable evidence with a
`protected_overlap` reason code without becoming locked.

`policy.minimum_age` is always the classic filter age actually passed in
`opts.Age`, including on the mixed auto-guided route. `policy.agent_state_grace`
is the configured `--agent-state-grace` duration rendered by the same age
display as `minimum_age`, so the `24h` flag default is emitted as `"1d"`; `0` is
emitted as `"0d"` and disables the floor. It only gates default selection of
proof-classified orphaned `agent-state` rows. It does not change their
classification or make the classic `--age` filter apply to them. When guided
state exists, `policy.guided_min_idle_age` is additionally emitted with the
guided policy's minimum idle age. It is omitted for classic-only plans. Thus
the default auto-guided route reports `minimum_age: "7d"`,
`agent_state_grace: "1d"`, and `guided_min_idle_age: "3d"`; an explicit guided
route with its omitted age uses `3d` for both guided and classic values.

`policy.relax_cache_age` is `true` when official regenerable caches ignore
`--age` because of `--pressure` or automatic critical home-volume selection.
It is omitted when cache age was not relaxed, so `schema_version` stays `1`.
Row `volume_pressure` reasons still name which caches were selected that way.
Under that rewrite, `--include-paths` owner/exact rows on the same physical
command target share the rewritten owner argv (for example `uv cache clean
--force`).

`policy_decision: "reviewable"` is no longer guided-only. A classic
(`--no-guide`) plan now emits it for a proof-classified orphaned `agent-state`
row held by `agent_state_grace`. A consumer that keyed `reviewable` to the
guided route must stop doing so; the value means "not selected by default" on
either route. It is still not an offer: the held row is reported as evidence but
never enters the selection candidate set.

The stable agent-state policy reason codes are:

| Code | Meaning |
| ---- | ------- |
| `agent_state_orphaned` | Recorded working directories are proven absent and the entry is eligible for selection. |
| `agent_state_min_idle_age` | The entry is proven orphaned but its `mod_time` is inside `agent_state_grace`, so it is not selected by default. Rerun with a shorter or zero `--agent-state-grace` to clean it. |
| `agent_state_live` | At least one recorded working directory still exists. |
| `agent_state_undetermined` | The recorded working-directory evidence is inconclusive. |

The byte accounting invariants are:

- bytes are owned by `physical_targets`; rows do not carry sizes;
- `physical_bytes` includes every emitted containment-disjoint physical target,
  including skipped and protected inventory;
- `selected_bytes` is the actionable subset of `physical_bytes`;
- `selected + reviewable + protected + skipped` equals `physical_targets`;
- the corresponding byte totals sum to `physical_bytes`;
- changing exact or nested logical row counts does not inflate physical counts
  or bytes.

The human cleanup review uses evaluated policy descriptions, not machine reason
codes. Guided rows keep their aggregate explanation once; reason entries with
empty descriptions are omitted from human text, while all stable codes remain
available in the JSON plan.

### `exclusions` object (additive)

Present only when user exclusions (`--exclude` flags, the per-user
`$XDG_CONFIG_HOME/aibris/ignore` file, or repo-local `.aibris-ignore` files)
were honored or rejected. The object uses the same `excluded_count` /
`scopes` / `rejected` shape as scan JSON (see above). It is omitted when no
exclusion configuration was present, so `schema_version` stays `1`.

Exclusions remain discovery-hide: excluded items are absent from
`physical_targets` and `rows`, and exclusions never add targets or broaden
deletion authority. Last-scan cache reuse is skipped when `--exclude` is
requested, and a cached scan that already applied exclusions is not reused for
a later unfiltered clean.

### `protect_paths` object (additive, clean-only)

Present only when `--protect-path` flags were honored or rejected. The object
uses the same `scopes` / `rejected` row shape as `exclusions` (see above). It
is omitted when no protect-path flags were present, so `schema_version` stays
`1`. Scan JSON never includes this object; `--protect-path` remains clean-only.

| Field | Type | Description |
| ----- | ---- | ----------- |
| `protected_count` | integer | Inventory items pinned by honored protect-path flags |
| `scopes` | array | Honored protect-path patterns with their canonical path, `source` (`flag`), and the number of inventory items each protected. A pin that matched nothing is still listed with `count` 0. |
| `rejected` | array | Patterns not honored because they could not be scoped inside the approved scan roots, each with a `reason` |

Protect-path pins stay in the plan as protected; they never hide scan
inventory and never add targets.

## Clean execution receipt

Non-dry-run JSON execution emits a single top-level receipt:

```json
{
  "schema_version": 1,
  "document_type": "clean_receipt",
  "mode": "execute",
  "paths_included": false,
  "status": "succeeded",
  "plan": { "document_type": "clean_plan", "mode": "dry_run" },
  "totals": {
    "requested": 1,
    "removed": 1,
    "partial": 0,
    "failed": 0,
    "cancelled": 0,
    "protected": 0,
    "reviewable": 0,
    "skipped": 0,
    "freed_bytes": 4096
  },
  "physical_targets": [
    {
      "id": "target-1",
      "decision": "selected",
      "state": "removed",
      "requested": true,
      "bytes": 4096,
      "freed_bytes": 4096,
      "physical_removed": true,
      "category": "node_modules",
      "tool": "node_modules",
      "cleanup_kind": "remove-path",
      "reason_codes": ["classic_eligible", "removed"]
    }
  ],
  "post_clean": {
    "volume": {
      "role": "home",
      "fs_type": "apfs",
      "id": "apfs-a1b2c3d4",
      "total_bytes": 500000000000,
      "used_bytes": 475000000000,
      "available_bytes": 25000000000,
      "used_percent": 95.0,
      "band": "critical",
      "debris_bytes": 30000000000
    },
    "local_apfs_snapshots": 2,
    "snapshot_thinning_recommended": true
  }
}
```

The embedded `plan` is the accepted plan built in the same process. Its
document-local `target-*` IDs are reused by receipt `physical_targets`; no
path-derived or externally supplied ID authorizes execution. Receipt target
rows are physical owners only. Logical rows remain inside the embedded plan
and never contribute bytes.

When exclusions were honored or rejected, the receipt repeats the same
additive `exclusions` object at the top level and on the embedded plan. The
object is omitted when no exclusion configuration was present. When
`--protect-path` flags were honored or rejected, the receipt repeats the same
additive `protect_paths` object at the top level and on the embedded plan. The
object is omitted when no protect-path flags were present.

`status` is one of `succeeded`, `partial_failure`, `failed`, or `cancelled`.
Only `succeeded` exits zero. Receipt accounting is physical-target based:

- `requested = removed + partial + failed + cancelled`;
- protected, reviewable, and skipped targets are not requested;
- `freed_bytes` is the observed reclaim `max(0, size_before − size_after)`
  measured with the same estimator as scan. Command-backed caches that keep
  their container still credit that delta; `physical_owner_present` is not a
  failure. Zero reclaim is success with `no_bytes_reclaimed`. Optional
  `residual_bytes` is the post-clean container size when the owner remains.
  Bytes are never inferred from logical rows;
- `partial_failure` means execution both made progress or left a partial
  mutation and encountered a partial, failed, or cancelled request;
- `failed` means at least one requested target failed without any successful
  or partial mutation; `cancelled` means requests were cancelled without a
  removal, partial mutation, or failure.

The default receipt is redacted exactly like the plan. With `--include-paths`,
physical target paths and the embedded plan's logical paths, projects, and
cleanup commands are included. Error and refusal reason codes remain stable
and path-free; external command output is never copied into JSON. A
`command_fallback_path_removal` reason code records that a missing planned
cleanup command reached its safe path-removal fallback. `no_bytes_reclaimed`
records a successful command that did not shrink the container.

The mutation-boundary refusal codes are also in the supported reason catalog:

| Code | Meaning |
| ---- | ------- |
| `cleanup_recipe_changed` | The current cleanup recipe differs from the prepared recipe; execution is refused before mutation. |
| `cache_leaf_symlink` | A catalog path-removal cache has a symlink or reparse point (Windows junction) leaf: plan `policy_decision` and `decision` are `skipped`, its bytes are excluded from `selected_bytes`, and execution rechecks/refuses it because link removal would leave the measured referent bytes behind. The uv command route is unchanged. |
| `go_cache_unverified` | The live catalog cannot verify a `go-build` cache. An existing real directory rejected by its top-level layout appears in scan with measured bytes and a human `reason` naming the cause (foreign entry, symlink, wrong type, or unreadable layout); overrides without Go's README signature stay hidden. Standalone cleanup `policy_decision` and `decision` are `skipped`, and bytes are excluded from `selected_bytes`. Cached inventory never authorizes Go cache selection: still-rejected caches remain ineligible regardless of age, pressure, or `--force`; a now-valid cache uses normal eligibility. When another provider independently selects the same physical path, existing overlap policy preserves `policy_decision=skipped` but inherits `decision=selected` and the selected physical target's byte accounting. Whole-cache-root removal is unchanged. Additive in 0.16.0; `schema_version` stays 1. |
| `worktree_evidence_changed` | Current worktree Git evidence differs from the prepared evidence; execution is refused before mutation. |
| `activity_evidence_changed` | A guided active unit has a later member session activity time than reviewed (a new session, or an append that moves an existing session file's modification time), a current recent-activity lock, unavailable activity evidence (including Orca aggregation), or missing/mismatched review identity; the barrier refuses mutation. |

`cache_leaf_symlink` (added in 0.14.1) is used in plans as well as execution
receipts. A plan marks the cache `skipped`; an execution that still meets a
symlink or reparse point (Windows junction) leaf refuses it and the receipt
target is `failed`. The reason code and `schema_version` (1) are unchanged.
Skipped cache bytes remain in physical/skipped totals, rather than being
credited as selectable or reclaimed bytes.

`cleanup_recipe_changed` also covers removed recipes and mismatched tool,
category, canonical target, or argv. It does not trigger a path-removal fallback.
`worktree_evidence_changed` covers orphaned Git/member/marker drift, including
symlinked `.git` markers; it never upgrades an orphan request to active removal.
`activity_evidence_changed` is additive (#627), with no new JSON field and
`schema_version` still 1. Review and barriers incrementally refresh session
stores and reuse unchanged path/mtime/size records. The code appears in guided
`--receipt-file` receipts, and human output explains the refusal. Guided
execution is unavailable with `--json`; JSON plans never contain this code.
Guided receipts record a pre-mutation refusal as `failed`, with
`physical_removed=false` and zero reclaimed bytes. If an earlier member was
already removed before a later barrier refusal, known progress is retained as
`partial` with `partial_failure` and `activity_evidence_changed`.
These codes preserve the specific refusal instead of using `execution_failed`.
Re-scan and review a new plan before retrying; `--force` does not bypass the
revalidation.

Every receipt carries a path-free top-level `post_clean` object. Its `volume`
uses the same shape as the scan document's `volume` (omitted when volume
inspection is unavailable), so agents can see post-cleanup pressure on the
volume that contains `$HOME`. `volume.debris_bytes` counts owners that
survived execution. A target that was not mutated keeps its pre-clean size.
A measured residual, including a known zero, replaces that size, and freed
bytes are not added again. Physically removed owners are omitted. A target
whose residual was not measured after a mutation is omitted too, rather than
reported as zero or as its stale pre-clean size. `local_apfs_snapshots` is the number of local
APFS snapshots still holding blocks after cleanup, or the string
`"unavailable"` when they cannot be listed; it never includes snapshot
identifiers or timestamps. When at least one snapshot remains,
`snapshot_thinning_recommended` is `true`, pointing agents at
`aibris clean --apfs-snapshots`; it is omitted otherwise. The receipt never
thins snapshots itself, and classic or strip runs are unaffected.

### Receipt file sink

`--receipt-file <path>` writes the same versioned `clean_receipt` document to
an explicit file sink:

```bash
aibris clean --guide --force --receipt-file cleanup.json
aibris clean --no-guide --json --force --receipt-file cleanup.json
```

It is available on the guided route and on the `--json` route. On the guided
route stdout stays the human review surface and the file is the only
machine-readable output; on the `--json` route the file content is
byte-identical to the receipt printed on stdout. The document is the same one
described above: same `schema_version`, `document_type`, `mode`, embedded
`plan` with `mode: "dry_run"`, accounting, and reason codes. Its embedded plan
is rendered from the plan the guided review accepted, so a row de-selected in
review appears as a non-requested physical target.

Redaction is identical to the JSON route: paths, projects, and cleanup
commands stay out of the file unless `--include-paths` is supplied, and
`--include-paths` is accepted together with `--receipt-file` on the guided
route for that reason. Because the document can then contain absolute paths,
the file is created with mode `0600` and truncated if it already exists.
A symlink, reparse-point, or other non-regular leaf is refused before
anything is removed.
The sink is bound to the directory checked at that point: a parent symlink
still resolves, and a later retarget or a leaf alias swapped in before the
write cannot redirect the document.

`--receipt-file` requires an execution run. It is refused with `--dry-run`,
which performs no execution, and on the classic human route, which already has
`--json` for a receipt; the classic refusal is emitted before any mutation,
including when the route resolves to classic only after the scan. It does not
change the `--json --guide` refusal: non-dry-run `clean --json --guide` is
still rejected before scanning or mutation.

The file is written by a run that reaches execution. A guided run that returns
earlier — an aborted review, an empty selection, nothing surviving overlap
safety, or a declined final confirmation — deletes nothing and writes no
receipt file. A run that cannot resolve a physical target identity for the
receipt stops before the confirmation prompt and before any mutation, and exits
non-zero: a receipt whose accounting cannot be trusted is never worth a
deletion. Guided receipts bind typed prepared targets to document-local IDs
before mutation, using the same binding as JSON execution. Duplicate prepared
identities, missing or unknown execution identities, duplicate outcomes, or a
prepared target with neither an execution outcome nor an interactive disposition
are explicit invariant errors. Execution and interactive dispositions carry
these captured identities without resolving target paths again. An identity
error detected before any mutation may prevent receipt emission. After mutation,
known outcomes are preserved in the receipt and the run exits non-zero. Missing
outcomes fail as `execution_not_recorded`; conflicting outcomes fail as
`execution_identity_invalid`, retaining known physical removal and byte
accounting without counting duplicates twice. Valid receipts keep schema
version 1, the existing reason codes, and the same path redaction. Receipt status and exit status agree as
they do on the `--json` route: only a `succeeded` status exits zero. The one exception is the sink
itself — a failure to write the file after a successful cleanup is reported on
stderr and exits non-zero even though the document it could not store says
`succeeded`. That reports a missing artifact, never a failed deletion.

Guided `--interactive` execution reports every prepared target with the same
vocabulary the `--json --interactive` route publishes. Declining a target at
its per-target prompt is a normal outcome, not a missing one: it is reported
as `state: "skipped"`, `requested: false`, reason `not_confirmed`. A declined
target therefore leaves receipt status and exit status exactly as they are
without `--receipt-file`, and a run whose only non-removal is a decline still
ends `succeeded` and exits zero.

A target whose confirmation never arrives — the operator's input ends before
the prompt is answered — is a cancelled request instead: `state: "cancelled"`,
`requested: true`, reason `confirmation_cancelled`, matching the JSON
interactive route. A cancelled request is not a completed run, so the receipt
status is `cancelled` (or `partial_failure` beside a removal) and the run
exits non-zero, while the same run without `--receipt-file` stops at the
unanswered prompt and exits zero.

A target the plan selected but deletion-time overlap safety refused is reported
as `state: "failed"`, `requested: true`, reason `safety_refused`, the same code
the classic JSON route uses. The refusal is also printed on the human surface,
which without `--receipt-file` still exits zero.

The fail-closed `execution_not_recorded` outcome — `state: "failed"`,
`physical_removed: false`, `freed_bytes: 0`, `requested: true` — remains the
backstop for a requested target that reaches the end of a run with no recorded
outcome at all. It reports a missing outcome, not a failed deletion.
