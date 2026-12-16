# aibris Category Reference

`aibris` groups debris by category so users and agents can target one kind of
AI-workflow artifact without broad filesystem cleanup.

## Content Kinds

Everything aibris touches falls into one of three kinds. They differ in what
mutation is ever authorized and in what a timestamp can mean.

1. **Agent state stores** — the product subject. Git worktrees, session and
   transcript stores, and recorded-cwd project stores created by AI coding
   tools. Mutation is always evidence-based and never relies on age alone:
   worktrees require validated `.git` health (classic cleanup still applies
   its age/status filters; guided review applies its own locks and holds),
   and agent-state entries require a recorded working directory proven absent
   (#138), which remains the proof-based classification rule. A minimum idle
   age gates only default selection of a proven orphan; it does not replace
   that proof. Read-only retention
   inventory (codex-sessions) adds a non-authorizing UTC-month surface
   ([PROTECTED_RETENTION.md](PROTECTED_RETENTION.md)).
2. **Generic build debris** — complementary coverage so `scan` is a complete
   picture of one home: `node_modules`, build caches, pip/uv caches. General-
   purpose cleaners already handle these; aibris includes them but does not
   compete on them (see [SPEC.md](SPEC.md) non-goals).
3. **Installed content** — never debris: packages, plugins, extensions, and
   application bundles. Excluded from every provider, inventory, and cleanup
   surface ([Store-Nature Planning Taxonomy](#store-nature-planning-taxonomy-issue-142)).

### Age-semantics asymmetry

A session transcript's mtime tracks its latest write: resumed and long-running
Codex sessions append to the existing rollout file, sometimes days after its
first `session_meta` record. Session activity uses the later of that start
timestamp and the file modification time for worktree, member, and project
decisions. UTC-month retention buckets and age presentation describe the
current file mtime; they do not imply that the transcript is immutable.
A global cache directory's mtime tracks continuous use
and can never satisfy a fixed age gate, so age-based cleanup is structurally
weak for generic build debris. This asymmetry is why agent state never relies
on age for classification: proof-based recorded-cwd classification remains the
safety rule for `agent-state`, while `--agent-state-grace` applies the store's
`ModTime` only as a recency floor for default selection. The classic `--age`
filter does not apply, and the retention inventory is a read-only mtime-based
snapshot rather than an age-based deletion path.

## Categories

| Category | Default clean | Risk | Description |
| ---------- | --------------- | ------ | ------------- |
| `worktree` | classic: orphaned only; guided: evidence-based | low | Temporary Git worktrees discovered under `$HOME` by worktree directory conventions (`worktrees`, `worktree-*`, `*-worktrees`, …), plus linked siblings under scan roots from an already-found member's `.git/worktrees/*/gitdir`. Validated `.git` metadata required; a missing gitdir is `orphaned` only when local absence is proven, unverified absence (for example a disconnected volume) stays review-only `plain-dir`, and a proof error is a provider error. Classic filters exclude active worktrees unless `--include-active-worktrees` is set. Guided review admits every tool's **active** units and may recommend safe linked ones. `plain-dir` / review-only owners are never selected. `clean --strip` is a third disposition: it removes inventoried regenerable subtrees from protected units without deleting the unit. |
| `node_modules` | yes | medium | Project dependency folders under `$HOME` scan roots. They can be recreated with package managers. |
| `build-cache` | yes | medium | Go, Xcode, Gradle, npm (`_cacache` and the `npx` cache), Cargo, Homebrew, CocoaPods, and Dart analysis caches. They are rebuildable but may slow the next build. |
| `other-cache` | yes | low | pip and uv package caches. |
| `agent-state` | orphaned only | low | Claude and Cursor project-store entries and Grok session-store entries are classified from recorded working directories. The classification is proof-based; `--agent-state-grace` gates default selection of proven orphaned entries, while `live` and `undetermined` entries are always protected. |
| `ai-logs` | no | high | AI tool logs, archived sessions, file history, and similar records. Requires `--risky`. |

Unknown or future categories should stay risky until they have explicit safety
rules.

Worktree discovery's finite registry contains `<resolved Codex home>/worktrees`,
`~/.relay/worktrees`, `~/.gstack/worktrees`,
`~/.config/superpowers/worktrees`, and each immediate directory
`~/orca/workspaces/<repo>`. Orca reads only that workspace directory's children,
skipping symlinks, non-directories, and Git checkouts with their own `.git`.
Workspace and repository symlink targets cannot reappear through convention
fallback.
Each `<repo>/<worktree>` is independently classified and is its own mutation
owner. Orca rows carry `source=orca`, `tool=unknown`; the containers and their
ancestors are protected whole targets.

Resolved Codex homes include `$CODEX_HOME` (default `~/.codex`),
`$AIBRIS_CODEX_HOMES`, and, on macOS, the verified default
`~/Library/Application Support/orca/codex-runtime-home/home`. Auto-discovery
requires a regular non-symlink `config.toml` plus a non-symlink `sessions/`
directory. A layout mismatch is ignored silently; `auth.json` is never read.
This home contributes worktrees, activity,
read-only sessions retention, and `ai-logs` requiring `--risky`. Homes and
their ancestors remain protected, and explicit `--root` never widens to an
excluded home. Custom Orca locations and other platforms' Orca Codex homes
remain outside this default registry.

Orca workspace CWDs are recognized in sessions from every resolved Codex home.
Guided review uses their newest session and requires complete activity evidence
from all homes. A recent session locks the worktree with `recent_activity`;
any unavailable or unqueried home locks it with `activity_evidence_unavailable`.
For both native Codex and Orca worktrees, a home needs a readable `sessions/`
directory, and each canonical session root's parent must equal the canonical
home. Both stores are checked with `Lstat` at Refresh and again at lookup:
`ErrNotExist` is allowed only for `archived_sessions/`; `sessions/` must exist.
A real directory is accepted. A symlink requires successful `Stat` as a
directory and a canonical parent equal to the home. Dangling symlinks,
non-directories, `ModeIrregular` stores (Windows junctions, mount points, or other
reparse points), and all other `Lstat`/`Stat` errors keep the unavailable-evidence
lock, as do archive-only homes and split roots. A whole-home symlink preserves activity when
roots and session CWDs resolve to the same canonical home. A Windows junction
or other `ModeIrregular` home cannot supply negative activity evidence and
keeps the unavailable-evidence lock. On Windows, a home whose final path
(`GetFinalPathNameByHandle`) differs from its canonical path keeps that lock
too: a junction, mount point, or subst drive in an ancestor can make session
cwd values use the target path while the home and its stores still look
readable. A final-path lookup failure keeps the lock. Refresh and lookup both
check, so a cached available home cannot bypass it.
Nested session-file symlinks remain excluded no-follow leaves. A nested symlink
that resolves to a directory, or whose target cannot be resolved, makes that
source unavailable because it may hide an unwalked session subtree.
Only Orca aggregation accepts proven absence of the unconfigured default
`$HOME/.codex` as zero activity: `CODEX_HOME` is empty, the home is not explicitly
listed in `AIBRIS_CODEX_HOMES`, and `Lstat` proves the home is absent or a real
non-symlink directory with both stores absent. Configured missing homes,
dangling or symlinked homes, archive-only homes, and I/O errors stay unavailable;
native worktrees never use this exception. Cached absence is rechecked at lookup.
Activity cache schema 7 rebuilds older caches without changing public JSON or
reason codes. Active Orca worktrees also keep the lock when the Orca home is
not discovered, including on non-macOS platforms or after a failed layout check.

## Protected Retention Is Not a Category

The canonical [protected-content retention contract](PROTECTED_RETENTION.md)
defines a separate authorization axis for session, transcript, run-manifest,
and generated-image stores. Its UTC-month aggregates are non-additive read-only
inventory projections, never executable `DebrisInfo` rows. The shipped surface
is the `codex-sessions` read-only inventory (top-level `retention` JSON object);
the retention selector, exact-member manifest, planner, and executor are parked
and remain unshipped CLI or provider surfaces. Nothing in the contract changes
current category risk, `agent-state` classification, #138 proof-based orphan
eligibility, or #151 overlap hard locks.

## Store-Nature Planning Taxonomy (Issue #142)

installed/regenerable/protected are planning taxonomy only, not `types.Category`, agent-state `classification`, a JSON field, or a current CLI selector.
The taxonomy records what a future provider may do; it does not make any of
these stores discoverable, selectable, or eligible today. When shallow metadata
cannot settle a store's nature, the decision fails closed to protected content.

| Store | Bounded evidence | Store-nature decision | Current and future consequence |
| --- | --- | --- | --- |
| `~/.codex/packages` | `standalone` has an installer lock, versioned architecture releases, and a `current` symlink to the active release. | Installed content | Excluded from providers, inventory, and every cleanup surface. No provider is planned. |
| `~/.codex/computer-use` | The directory contains the Codex Computer Use application bundle with bundle identity `com.openai.sky.CUAService`. | Installed content | Excluded from providers, inventory, and every cleanup surface. No provider is planned. |
| `~/.codex/tmp` | In the 2026-07-31 observation, the literal `~/.codex/tmp/path/` directory contained direct `codex-arg*` directories with paired `applypatch` and `apply_patch` shims; no upstream contract established that `path/` is a stable name. | Regenerable residue | Currently undiscovered, unselectable, and ineligible. A future L2 may consider only direct children of the tmp root, and only after each child passes the ownership and active-use/TOCTOU contract below. A basename such as `path/` is evidence, not identity or an allowlist; L2 must never delete the whole tmp root. |
| `~/.codex/generated_images` | ID directories contain generated PNG artifacts, which are user artifacts rather than a cache reconstruction input. | Protected content | Must not be default-clean or become deletable through `--risky` alone. Explicit retention-selection machinery remains parked with #139's re-scope; the read-only inventory contract does not make it selectable. |
| `~/.codex/sqlite` | Database filenames and schema names cover goals, threads, jobs, history snapshots, memories, logs, and state; live databases also have sidecar family members. | Protected content | Must not be default-clean or become deletable through `--risky` alone. A future provider is inventory-only unless it satisfies the fail-closed quiescence, family-registry, and atomic-manifest contract below. |
| `~/.cursor/ai-tracking` | `ai-code-tracking.db` schema names cover tracked-file content, conversation summaries, scored commits, deleted files, and tracking state. | Protected content | Must not be default-clean or become deletable through `--risky` alone. A future provider is inventory-only unless it satisfies the fail-closed quiescence, family-registry, and atomic-manifest contract below. |

This freezes the downstream split. The separate protected-content runtime
model is now fixed in [PROTECTED_RETENTION.md](PROTECTED_RETENTION.md); the
shipped surface is the read-only `codex-sessions` inventory, and its
providers, JSON projection, selector, planner, and executor for other stores
remain unshipped:

- L2 may add only direct child units of `~/.codex/tmp`. The observed `path/`
  child is one example, not a stable selector. Its `codex-arg*` descendants and
  shim entries are evidence inside that unit, not independently selectable or
  deletable units. L2 must enumerate every direct child, evaluate it by the
  versioned safety contract below, and surface an unsupported child as
  protected and ineligible rather than silently skipping it. L2 must never
  delete `~/.codex/tmp` itself.
- L3 (and the #142 execution layer generally) does not wait on #139: the
  re-scoped #139 ships only the read-only inventory, with no retention
  selection contract. Generated images, Codex SQLite, and Cursor AI tracking
  therefore remain inventory-only and protected from every cleanup surface
  until a future leaf ships that explicit selection machinery. The inventory
  document alone does not unblock #142 L2 or L3 execution.
- Installed content receives no provider. Uncertainty never widens cleanup
  eligibility.

L2 and L3 are blocked, not locally implementable leaves. In addition to the
(no-longer-applicable) #139 L1 gate, each relevant upstream producer must
first expose or document
a producer-documented, versioned layout/identity contract plus a cooperative
lock, lease, shutdown, or pause/fencing protocol honored by every writer. That
is the unblock signal for the existing fail-closed proofs; aibris cannot
manufacture producer cooperation locally. If the signal never exists, affected
tmp units remain ineligible and affected protected stores remain
non-executable and inventory-only indefinitely.

### Codex tmp implementation scope (Issue #600)

Decision at the `a34ae5b` audit base: **keep the unregistered implementation
as an executable contract experiment**, not a supported cleanup feature.
The default adapter registry contains no tmp provider; production scanner and
clean command paths do not construct or call it. Only adapter tests supply
synthetic admitted layouts and cooperative exclusion. Public scanner/CLI
tests separately preserve the current behavior: tmp content in either the
default or relocated Codex home produces no cleanup candidate, even with
`--risky` and `--force`.

Keep the existing layout, snapshot, platform identity, and fence code together
with its hermetic tests. They exercise unknown descendants and symlink targets,
incomplete writer coverage, tmp-root rejection, and creation, mutation, rename,
and fence-loss refusal at the deletion boundary. Removing or shrinking this
code would discard these executable safety examples without changing a user
path; documenting their limited role is the smaller maintenance change.

The in-process cooperative exclusion model is a test model, not an upstream
lock or proof that real Codex writers cooperate. Retention does not approve a
producer layout or make this implementation ready for registration. Revisit
adoption only when upstream documents a versioned layout/identity contract
and an observable lock, lease, shutdown, or pause/fencing protocol honored by
**all** GUI, CLI, apply-patch, supervisor, and helper writers throughout
enumeration and deletion. Verify that evidence for every supported
release/channel with fixtures and platform race tests against the contract
below. Until then, keep tmp undiscovered, unselectable, and ineligible; never
delete the whole tmp root or bypass exclusion. No replacement protocol or
maintenance framework is introduced by this decision.

### L2 tmp ownership and race-safety contract

Before a tmp provider can be registered, each supported Codex release/channel
and layout must have a versioned recognizer, fixtures, and these fail-closed
proofs:

- **Ownership:** the candidate resolves to one canonical, non-symlink direct
  child of the canonical tmp root, and producer-issued identity evidence or a
  documented upstream layout tied to the detected Codex version accounts for
  the child and every descendant. A basename, age, paired shim names, process
  name, or current absence of a writer is not ownership proof. An unknown
  version, entry type, link target, or descendant keeps the whole child
  protected. Every descendant symlink and its target is inventoried and must be
  accounted for; an unknown target keeps the whole child protected.
- **Active use:** before enumeration, L2 acquires a producer-cooperative
  exclusive lock, lease, or pause handshake with an observable ownership or
  fencing token. Every writer must consult it, so none can start or mutate the
  unit until deletion finishes. The writer registry must cover the Codex
  GUI application, Codex CLI, apply-patch launchers and callers, and Codex/agent
  supervisor or helper processes. Process-name checks, `lsof`, `/proc`, and
  open-handle snapshots are advisory evidence only; if any writer is unknown
  or does not participate in the same exclusion protocol, the unit is
  ineligible.
- **TOCTOU:** while exclusion is held, L2 records the canonical path, file
  identities, complete member set, entry types, link targets, sizes, and
  modification times. It re-enumerates and compares that snapshot, including
  canonical-path and link-target revalidation, immediately before mutation.
  An eligible direct-child unit may be removed recursively, including its
  contained ordinary files and directories. For each symlink encountered
  inside the unit, deletion unlinks only the symlink directory entry and never
  follows, traverses, removes, or mutates the symlink target. L2 deletes only
  while exclusion remains held and aborts the whole
  unit on lock loss or any mismatch. No partial deletion or byte credit is
  allowed.
- **Tests:** fixtures must cover every supported version/layout plus unknown
  direct children. Platform tests must race creation, mutation, rename, and
  exclusion loss from each writer class and prove that every race leaves the
  unit intact and ineligible.

### L3 protected-store inventory contract

The family definition is deliberately open and registry-driven, not an
exhaustive suffix list. Each supported store format/version must have a
versioned family registry that scans the bounded store directory and assigns
every entry to one primary database family or explicitly classifies it as
unrelated. The initial engine-companion conventions are `-wal`, `-shm`,
`-journal`, `.wal`, `.shm`, and `.journal`. `.backup` and `.bak` are independent
protected artifacts, not SQLite engine companions; only a later
store-specific, versioned contract may separately prove and register an
association. The registry remains open: a newly observed store-specific
journal, backup, or sidecar convention requires a registry and fixture update
before inventory resumes. Any entry the registry cannot assign or prove
unrelated makes the affected store incomplete, protected, and
non-inventoriable; it is never ignored.

A complete database family is one primary database plus every entry assigned
to it by that registry. One atomic manifest is one immutable record for the
complete family, listing each member's canonical path, file identity, size, and
modification time. Process quiescence means a producer-cooperative exclusive
lock, lease, shutdown, or pause protocol with an observable ownership or
fencing token prevents every registered database owner and background writer
from opening, creating, renaming, or modifying any store member. Each supported
store/version must register all such writers, including its application,
database connections, indexing or sync workers, and agent or supervisor
helpers. Exclusion is acquired before the first directory enumeration, its
token is revalidated before and after each publication step, and it is held
without interruption until after publication and directory durability are
confirmed. An unknown or non-participating writer means quiescence is
unprovable. `lsof`, `/proc`, process-name checks, and point-in-time open-handle
enumeration do not prove quiescence on any platform.

While quiescence is held, L3 captures the family, writes and syncs a temporary
manifest, re-enumerates and compares the family and exclusion token, atomically
replaces the same-directory destination, makes the directory entry durable,
and verifies the token again before releasing exclusion. The provider may emit
or accept that manifest as inventory only after every step succeeds; a file
left by an interrupted or previous attempt is never inventory evidence. Lock
loss or other mid-publish violation, a non-participating writer, membership or
metadata drift, sync or replace failure, or a platform without the required
atomic-replace and directory-durability primitives aborts the operation,
removes attempt files where exclusion still permits it, and emits no inventory.
The future L3 contract must define a supported-platform/filesystem capability
matrix and runtime probes for atomic replacement and directory durability; a
missing or failed capability is an abort condition. Platform and
fault-injection tests must cover writer races, new sidecars, lock loss before
and after replacement, and every publication failure. Until those proofs
exist, Codex SQLite and Cursor AI tracking remain protected and inventory-only
in planning, with no L3 provider.

## Agent-State Classification

The `classification` field applies to `agent-state` entries and is omitted for
other categories:

| Classification | Meaning | Cleanup eligibility |
| ---------------- | --------- | --------------------- |
| `live` | At least one recorded working directory still exists. | Protected |
| `orphaned` | Every usable recorded working directory is proven absent. | Excluded from default selection inside the minimum idle age; default-selected after it. The classification itself is proof-based. |
| `undetermined` | Recorded working-directory evidence is missing, unreadable, ambiguous, or otherwise inconclusive. | Protected |

Classification takes precedence over the classic `--age` filter because every
usable recorded working directory being absent proves the associated work is
gone and resume is already impossible. Directory modification time cannot strengthen or weaken
that proof; `item.ModTime` only determines whether a proven orphan is inside
the minimum idle window for default selection. `item.ModTime` for an
agent-state store is the newest modification found anywhere inside it, not the
store directory's own mtime, because a session that keeps appending to a file
already in the store never touches the directory again.

An entry inside that window never enters the selection candidate set. It is
therefore not a togglable row: it is not offered under `--interactive`, in the
guided unified review, or as a JSON execution target. It does stay visible in
the plan as non-selected evidence, with `policy_decision` `reviewable`, which
here means "not selected by default" — the plan reports it rather than offering
it. Cleaning it means rerunning with `--agent-state-grace 0` or a shorter value,
or waiting for the floor to elapse.

Classification also applies across category boundaries. A `live` or
`undetermined` agent-state row that contains, is contained by, or exactly
aliases another cleanup target shields that target's complete physical
component. Conversely, a generic outer owner containing one or more orphaned
agent-state rows inherits every child revalidation obligation. The outer owner
is counted once; nested agent-state rows remain zero-byte evidence with their
canonical path, tool, classification, policy reason, overlap reason, and final
revalidation outcome.

## Tool Mapping

| Tool | Category | Notes |
| ------ | ---------- | ------- |
| `codex` | `worktree` | Path-derived source `.codex`. |
| `claude` | `worktree` | Path-derived source `.claude`. |
| `claude` | `agent-state` | `~/.claude/projects` entries classified from session `cwd` metadata. |
| `cursor` | `agent-state` | `~/.cursor/projects` entries classified from all distinct usable `workspacePath=` values in `worker.log`; any live workspace wins. |
| `grok` | `agent-state` | `~/.grok/sessions` entries classified from the URL-encoded cwd name corroborated by every session's `prompt_context.json` `working_directory`. |
| `unknown` | `worktree` | Generic worktree convention discovery for future or local tools; inspect `source` for the path-derived owner. |
| `node_modules` | `node_modules` | Dependency directories under scan roots, defaulting to `$HOME`. |
| `build-cache` | `build-cache` | Language and platform build caches. |
| `pip-cache` | `other-cache` | Python package caches. |
| `windsurf` | `ai-logs` | Windsurf logs and cache-style AI artifacts. |
| `ai-logs` | `ai-logs` | Codex and Claude log/history locations. |

Cursor project-store migration is explicit at the category boundary:
`--category ai-logs` no longer matches `~/.cursor/projects`, while
`--category agent-state` now does. An orphaned Cursor entry is classified
immediately when its recorded workspace is proven absent, but default cleanup
waits for `--agent-state-grace`; during that window it is excluded from default
selection and cleaning it requires rerunning with a lower or zero grace. A
`live` or `undetermined` entry is protected even with
`--risky --force`. The `ai-logs` category is not empty: it still includes the
Windsurf adapter and the generic AI log provider.

## Filter Semantics

`aibris clean` combines filters with AND semantics:

```bash
aibris clean --category worktree --tool codex --age 7d --dry-run
```

This explicit selector uses classic cleanup and means:

- category must be `worktree`
- tool must be `codex`
- item must be older than 7 days
- risky categories are excluded unless `--risky` is set
- active worktrees are excluded unless `--include-active-worktrees` is set

Empty `--category` means all categories allowed by `--risky`. Empty `--tool`
means all tools.

With no classic selector, plain `clean` uses guided worktree review when
validated active pressure reaches 256 MB or three physical units. Admission is
tool-neutral: every tool's **active** units can enter review. A registered
session-activity reader exists only for Codex; other tools stay reviewable with
`activity_source_not_registered` and are never auto-recommended. Guided cleanup
groups members by physical target, groups retention by canonical Git
common-dir, and classifies rows as recommended, reviewable, or locked. Its
independent defaults are a 6-hour recent-activity hard lock, three retained
units per repository, a 3-day minimum idle age, and a 256 MB recommendation
threshold. Missing upstream does not lock a row; dirty state, unavailable
evidence, and an unreferenced detached HEAD do. `plain-dir` rows stay
review-only and never enter the plan. Empty leftover members and the
registered sidecar `.orca-worktree-trash` are not mixed markers.

Guided review incrementally refreshes session activity even inside the
15-minute cache window, reusing unchanged path/mtime/size records. Prepared
active targets retain each member's review-time session activity timestamp and
availability. Refresh runs before the member loop, before each member removal
and before the owner removal, applying the same activity lookup and lock policy.
A newer member session activity time (including an append to an existing
session after review), a current recent lock, or unavailable evidence
(including any required Orca home) keeps the unit
with receipt reason `activity_evidence_changed`. Classic and orphaned targets
are unchanged; `--force` skips confirmation only.

`clean --strip` is a third disposition beside protect and delete. It removes
only inventoried regenerable subtrees from units that deletion would protect.
It never deletes the unit, its branch, or uncommitted work. Strip refuses a
unit whose working directory sits inside the unit or an inventoried subtree.

Scan roots default to `$HOME`. Use repeatable `--root` flags to narrow scope.
Explicit `--root` is a hard boundary and does not pull in uncovered Codex homes:

```bash
aibris scan --root ~/.codex --json
aibris clean --root ~/path/to/project --category node_modules --dry-run
```

Roots must resolve under `$HOME`; `/`, `/tmp`, and symlink escapes are rejected.

Supported command-backed cleanup:

| Item | Command |
| ------ | --------- |
| `uv` | `uv cache clean` (`uv cache clean --force` under `--pressure` or a critical home volume) |

If the command is not found (`exec.ErrNotFound`), aibris falls back to safe
path removal. If lookup fails for another reason, including a refusal to run
an executable found relative to the current directory, or the command runs and
fails, aibris reports the error and does not remove the path.

Go cache cleanup uses gated removal of the verified GOCACHE directory without
running `go`, so cleanup cannot cause Go telemetry counter writes or uploads,
select/download a toolchain, or access module/workspace files. This also removes
`GOCACHE/fuzz`, `README`, and `trim.txt`; the reported size includes all of them.
Go [recreates the directory and README on next use](https://go.dev/src/cmd/go/internal/cache/default.go).
Unlike `go clean -cache`, which keeps the top directory, this removes the
directory itself; Go recreates it with default permissions, so custom
permissions or ACLs on the cache root are not preserved.
Explicit GOCACHE settings from the environment or GOENV file require a regular,
non-symlink `README` beginning with
`This directory holds cached build artifacts from the Go build system.`
(Go's `cacheREADME` in that source). Failed signature checks silently omit
the target;
the default `os.UserCacheDir()/go-build` needs no signature and also uses
whole-directory removal. Both default and override paths require a Go-only
layout at the top level: regular files `README`, `trim.txt`, `testexpire.txt`,
`log.txt`, and Finder's `.DS_Store`; a `fuzz` directory; and directories
matching `^[0-9a-f]{2}$`.
The allowed entries follow Go's
[cache implementation](https://go.dev/src/cmd/go/internal/cache/cache.go) and
[clean implementation](https://go.dev/src/cmd/go/internal/clean/clean.go).
Other entries, symlinks, wrong file types, and unreadable layouts exclude
the directory from the cleanup allowlist, including under cache-age relaxation.
An existing real directory rejected by layout appears in scan with measured
bytes and the specific cause. Overrides without the README signature remain
hidden. Cleanup reports `skipped` with `go_cache_unverified`; the bytes count
toward scan totals but are excluded from `selected_bytes`. Cached rows use the
live catalog: still-rejected caches cannot authorize Go cache selection, even
with a minimal age, pressure relaxation, or `--force`; now-valid caches use
normal eligibility. If another provider independently selects the same path,
existing overlap policy preserves the Go row's `policy_decision=skipped` but
inherits the selected physical target's `decision` and byte accounting.
The layout check reads only one directory level. The live path,
override signature, and layout are rechecked at the mutation boundary; a
foreign entry added after scan refuses removal.

The npm `_cacache` and Homebrew caches also use gated path removal.
Catalog cache path removal skips a symlink or reparse point (Windows junction)
leaf, excluding its referent size from selected bytes. Human dry-run audits
explain why it is skipped; JSON plans keep the `cache_leaf_symlink` reason code.
Removing the link would leave those measured bytes behind. Execution still rechecks the leaf and refuses symlinks or
reparse points introduced after planning. Ordinary directories and the uv command
route retain their policy. Cached inventories carrying the former Go or npm
command recipe are refused as `cleanup_recipe_changed`; run a fresh scan before
retrying.

Age values accept human units such as `7d`, `2w`, `1mo`, and `1y`. Use `mo` for
months; bare `m` keeps the Go duration meaning of minutes.

## Agent Integration Pattern

After scanning and receiving approval, choose one of these distinct branches.

### Selector-preserving cleanup

For a scoped cleanup, the preview and execution commands must be identical
except that execution removes `--dry-run`. Preserve every user-approved
`--category`, `--tool`, repeatable `--root`, and `--age` value, plus applicable
routing and safety flags such as `--guide`, `--no-guide`, `--risky`,
`--include-active-worktrees`, `--interactive`, `--force`, and `--strip`. Never
follow a scoped preview with plain `aibris clean`.

```bash
aibris scan --json
aibris clean --no-guide --root ~/path/to/project --category worktree --tool codex --age 7d --include-active-worktrees --dry-run
aibris clean --no-guide --root ~/path/to/project --category worktree --tool codex --age 7d --include-active-worktrees
```

### No-selector guided worktree cleanup

Use the plain-command pair only when the user approved an unscoped guided
worktree review and did not approve any CLI selector or safety flag:

```bash
aibris scan --json
aibris clean --dry-run
aibris clean
```

Agents should summarize worktrees by `source`, `project`, and `status`, ask the
user what to remove, route **active** units of every tool to guided review
(not `--include-active-worktrees` first), treat `plain-dir` as never-selected,
and offer `clean --strip` when protected checkouts hold regenerable subtrees.
Run a dry-run first, and only execute cleanup after a second explicit
confirmation. Classic active cleanup still needs `--include-active-worktrees`;
guided active cleanup needs an explicitly accepted recommended or reviewable
row. Active members are removed through non-forced Git worktree semantics with
branch-ref and parent-metadata verification.
