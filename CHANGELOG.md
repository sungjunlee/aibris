# Changelog

## [Unreleased]

### Fixed

- `scan` and `clean` fail when a user ignore file or a root `.aibris-ignore`
  exists but cannot be read (for example permission denied, or a directory at
  that path). Previously the read error was treated as an empty file, so the
  configured exclusions were dropped and a cached unfiltered scan could be
  reused for cleanup. A missing ignore file still contributes nothing.
- A Codex home whose Windows final path differs from its canonical path is
  unavailable at refresh and at lookup. A junction, mount point, or subst
  drive in an ancestor can no longer look like a readable store with no
  activity when a session cwd uses the target path. A final-path lookup
  failure stays unavailable. A cache that still marks the home available is
  refused at lookup. Public JSON and the activity cache schema are unchanged
  (#634).
- `clean` rescans when a user ignore file or a root `.aibris-ignore` is added
  after the cached scan, so the new exclusion is honored instead of reusing
  the unfiltered inventory (#661).
- `--protect-path` and `--exclude` honor an existing path whose name contains
  brackets. The brackets stay literal characters when that path exists, and a
  glob that does not name an existing path still expands (#662).
- An explicit-root last-scan cache is not reused when one of its targets
  resolves outside that root header. Symlinked spellings of the same root
  still match, including a macOS temp dir reached through `/var`. Default
  scans can still reuse targets from extra Codex homes that are not part of
  the recorded root header (#663).
- `scan` returns a context cancellation or deadline error when the caller
  cancels as a provider finishes, during inventory post-processing, or during
  the protected-content retention inventory. The command no longer reports
  that aborted scan as a successful complete result. A store-local retention
  failure still keeps the debris results and a partial retention projection (#655).
- Claude and Cursor project stores include an entry when `--root` is that
  entry. Sibling entries stay outside the scan, and a root nested inside an
  entry does not select the outer store (#656).
- Risky AI log directories (Codex `archived_sessions`, Claude `file-history`,
  and each Windsurf project directory) use the newest in-tree modification
  time for `--age`, and the pre-mutation check walks that tree. A write to an
  existing nested file keeps the directory until it ages out, including a
  write after the cleanup snapshot is prepared. Standalone log files still use
  their own modification time. The last-scan cache revision changes, so a
  snapshot from an earlier version is rescanned (#664).
- Recorded-cwd absence proof does not treat a cwd that exists, or that
  reappears while the ancestor walk runs, as a deleted project. The entry
  stays undetermined instead of orphaned. A cwd that is missing for the whole
  proof is unchanged (#665).
- Go build-cache discovery keeps the last `GOCACHE` assignment in the GOENV
  file, matching `go env`. A final empty value uses the default cache, and a
  final `off` selects no cache. Process `$GOCACHE` still wins, and the live
  revalidator uses the same path (#666).
- The Unix installer refuses a destination that is a directory or a symlink
  to a directory. `mv` previously moved the staged binary inside that
  directory and the script still reported success (#667).
- The Windows installer resolves `-Prefix` to an absolute directory before
  installing, updating PATH, or printing the PATH hint. A relative prefix is
  no longer stored on PATH as typed (#668).
- `clean` rejects positional arguments before it scans or deletes. An extra
  word, path, or operand after `--` is invalid usage, not a cleanup target;
  scope the scan with `--root` (#652).
- Grok session stores whose `prompt_context.json` repeats a top-level
  `working_directory`, including an escaped or case-insensitive alias, stay
  undetermined instead of keeping one owner. A single ownership key is
  unchanged, so an ordinary orphan remains eligible after
  `--agent-state-grace` (#650).
- Command-backed cleanup falls back to path removal only when lookup reports
  the authorized executable is not found (`exec.ErrNotFound`). A relative
  lookup refusal (`exec.ErrDot`, for example `PATH=.` with a local executable)
  is reported as a command failure, leaves the cache in place, and credits no
  freed bytes (#659).
- `--receipt-file` refuses a symlink or reparse-point leaf before cleanup and
  writes through the directory checked at that point. A receipt path can no
  longer recreate a removed target, and a parent symlink retargeted or a leaf
  alias swapped in afterward cannot redirect the write. Ordinary new and
  existing files stay owner-only `0600` (#653).
- `--receipt-file` rejects a named pipe or other non-regular leaf before
  confirmation or cleanup. On Unix the probe opens that path nonblocking and
  classifies the handle, so a FIFO cannot stall the command waiting for a
  writer (#653).
- Guided and JSON `post_clean` debris counts surviving owners. Targets that
  were not executed keep their pre-clean size, a measured residual replaces
  that size (including a known zero) without adding freed bytes again, removed
  owners stay excluded, and a post-mutation residual that was not measured is
  omitted instead of reported as zero or as the stale size (#654).

## [0.16.0] - 2026-10-09

### Added

- Scan rows for existing real Go cache directories rejected by their top-level
  layout, with measured bytes and the specific cause (foreign entry, symlink,
  wrong type, or unreadable layout). Standalone cleanup reports `skipped` with the additive
  reason code `go_cache_unverified`; scan totals include the bytes and
  `selected_bytes` excludes them. `schema_version` stays 1 (#619).

### Changed

- Go cache eligibility rechecks the live catalog before age or pressure rules,
  including for cached diagnostic rows. Still-rejected caches cannot authorize
  Go cache selection with a minimal age, pressure relaxation, or `--force`;
  now-valid layouts use normal eligibility. An independently selected target
  at the same path, including another catalog entry, keeps its decision and
  byte accounting; the Go row keeps `policy_decision=skipped` but inherits
  `decision=selected`, and those bytes count once toward `selected_bytes`.
  Overrides without Go's README signature remain hidden, and eligible cleanup
  still removes the whole cache root. The last-scan cache revision changes, so
  a snapshot from an earlier version is rescanned (#619).

## [0.15.2] - 2026-10-09

### Fixed

- Codex session activity uses the later of the first session start timestamp
  and file modification time, so resumed or long-running sessions appended in
  place keep worktrees protected. Guided review uses it for the 6h
  `recent_activity` lock, the 3d minimum idle age, and per-repository
  retention order; an append after review stops removal with
  `activity_evidence_changed` (a `partial` receipt if a member was already
  removed), even outside the 6h window. Worktree, member,
  and project aggregates share this activity time; session files are stat'ed directly so Windows
  directory listings cannot hide an open file's writes, and unchanged
  path/mtime/size records are still reused.
  Activity cache schema 7 rebuilds older caches; public JSON is unchanged (#636).
- A Codex home that is a Windows junction or other reparse point is
  unavailable at refresh and lookup, for native homes and Orca aggregation,
  instead of treating a recent session with a junction-target cwd as no
  activity. Native Windows CI covers both target-path and home-path cwd values
  (#634, #636).

## [0.15.1] - 2026-10-09

### Added

- Receipt reason code `activity_evidence_changed` for a guided active
  worktree that the pre-mutation barrier keeps because its session activity
  changed or became unavailable after review. It appears in guided
  `--receipt-file` receipts: `failed` when nothing was removed, or `partial`
  with `partial_failure` when an earlier member was already removed.
  `schema_version` stays 1 (#627).

### Changed

- Orca activity aggregation treats the proven absence of the unconfigured
  default `~/.codex` home, or of both its session stores, as zero activity, so
  Orca-only users can review active Orca worktrees. Configured missing homes,
  symlinked or archive-only homes, and I/O errors remain unavailable; native
  worktrees do not use the exception. Absence is re-proven at lookup and when
  the guided barrier refreshes. The
  activity cache revision changes, so older caches are rebuilt (#624).

### Fixed

- Guided review refreshes Codex session activity instead of reusing an index
  up to 15 minutes old. Guided removal refreshes again before the member loop,
  before each member removal, and before the owner removal, and stops when a
  member has a newer session than reviewed, current recent activity, or
  unavailable evidence. Unchanged session files are not read again (#627).
- Guided review keeps an active Codex worktree locked with
  `activity_evidence_unavailable` when its home cannot vouch for "no recent
  session", for native Codex worktrees as well as Orca ones. Both stores are
  checked at refresh and again at lookup: `sessions/` must exist and
  `archived_sessions/` may be missing; an existing store must be a real
  directory, or a symlink to a directory whose parent is the home, and must be
  listable. Dangling symlinks, non-directories, Windows junctions and other
  reparse points, symlinks resolving outside the home, and other errors keep
  the lock. Before,
  a symlinked or unmounted store could hide a recent session and leave the
  worktree reviewable. The check repeats at lookup (#623).
- Catalog cache path removal refuses Windows junctions and other
  reparse-point leaves in previews and at the mutation boundary, preserving
  both the leaf and its referent, with the existing `cache_leaf_symlink`
  reason code (#611).

## [0.15.0] - 2026-10-09

### Added

- Discover Orca's default `~/orca/workspaces/<repo>` containers, classifying
  each worktree as its own mutation owner. On macOS, a layout-verified Orca
  Codex home supplies worktrees, read-only retention, and `--risky` logs.
  Orca workspace activity uses the newest session across all resolved Codex
  homes. In guided review, unavailable home evidence (including a resolved
  home whose `sessions/` directory is missing or a dangling symlink, or whose
  session roots are split by a symlink) or an undiscovered Orca home locks
  active Orca worktrees with `activity_evidence_unavailable`. All resolved
  homes (primary, `$AIBRIS_CODEX_HOMES`, and verified Orca) contribute
  read-only retention aggregates. Homes, containers, and their ancestors are
  deletion-protected; explicit roots stay bounded. Skipped Orca symlink
  targets cannot reappear through convention fallback (#613).

### Security

- Build with Go 1.26.9. Earlier Go releases let `os.Root` follow Windows
  junctions out of the root (GO-2026-6604), which worktree strip uses through
  `safedelete.RemoveAllIn` (#626).

## [0.14.1] - 2026-10-08

### Fixed

- All clean prompts share one stdin line reader per run, preserving piped
  answers between guided/unified review and final or per-item confirmation.
  Cancellation still returns promptly and prevents reader reuse (#606).
- Guided execution receipts share typed prepared-target identity binding with
  JSON execution, retaining the identity captured before confirmation even if
  a symlinked target disappears. Identity errors after mutation keep the
  receipt with known cleanup outcomes and report `partial_failure` only when
  something was reclaimed; valid receipt JSON stays unchanged (#603).
- npm `_cacache` cleanup uses gated path removal instead of
  `npm cache clean --force`, so nothing is written outside the previewed
  target. Cached inventories with the old npm command refuse as
  `cleanup_recipe_changed` and require a fresh scan. Catalog cache path
  removal, including Homebrew, refuses symlink leaves with
  `cache_leaf_symlink` rather than crediting bytes left in the target (#605).
- Go cache cleanup no longer runs `go clean -cache`. It removes the verified
  cache directory through the deletion gate, so no `go` process runs: no
  telemetry writes or uploads, no toolchain or module access. Removal includes
  the fuzz cache and cache metadata. A directory qualifies only when every
  top-level entry is one Go creates (`README`, `trim.txt`, `testexpire.txt`,
  `log.txt`, `fuzz`, two-hex-digit directories) or Finder's `.DS_Store`; a
  `GOCACHE` override from the environment or the `GOENV` file must also carry
  Go's `README` signature. A directory with any other top-level entry is not a
  target. Both checks repeat right before removal. Cached inventories with the
  old Go command refuse as `cleanup_recipe_changed` and require a fresh scan
  (#605, #610).
- Cleanup previews skip every catalog path-route cache whose leaf is a
  symlink and exclude its bytes from the selected total, with an explanation
  in human output and `cache_leaf_symlink` in JSON, matching what execution
  does. The uv command route is unchanged (#611).
- Root `--help` lists Grok among agent-state providers; the list now comes
  from the provider registry (#607).

## [0.14.0] - 2026-10-08

### Added

- Receipt reason codes `cleanup_recipe_changed` and
  `worktree_evidence_changed`. They sit in the single supported reason-code
  catalog, alongside `activity_source_not_registered` (#596).
- Native Windows CI runs the full `internal/safedelete`,
  `internal/pathidentity`, and `internal/testutil` packages (#593). The
  PowerShell installer tests call the production `install.ps1` instead of
  inline copies of its guards (#595).

### Changed

- Cleanup commands are re-derived from the live cache catalog at execution;
  cached command lines are inventory only. Homebrew's cache is removed through
  the gated path route instead of `brew cleanup --prune=all`, so installed
  kegs are no longer touched (#587).
- `size` is apparent bytes from one walker on every platform: sparse files at
  their logical length, hardlinks counted once per target on Unix, and symlinks
  below a target not followed. The `du` fast path is removed and the last-scan
  cache revision changes (#598).
- Review, JSON projection, and execution share one domain plan per run with
  typed prepared evidence; a missing prepared target is an explicit error
  before any mutation (#590).
- Building the unified cleanup plan no longer scales cubically. On one
  machine, `BenchmarkUnifiedCleanupPlan` with 2,000 independent targets went
  from about 24 s to about 3 s (#591).
- Codex worktree activity reads every configured Codex home. An unreadable
  home is not treated as "no activity", and the activity cache records which
  homes it read (#592).
- Release publication and the Homebrew tap update depend on verification of
  the tagged commit; privileged actions and release tools are pinned; `make
  check`/`make test` include the perfharness module (#593).
- Current safety, release, and installer contracts are separated from dated
  history in the docs (#599). The unregistered Codex tmp implementation stays
  documented as unsupported (#600).

### Fixed

- A cached scan's orphaned worktree whose parent repository, marker, or members
  changed is refused at the mutation boundary, including during confirmation
  (#585).
- Claude session metadata reads an escaped spelling of the `cwd` key as
  `cwd`, so a live owner recorded that way is no longer missed. A record with
  a duplicate `cwd` key is not ownership evidence; unless another record
  proves a live owner, the store stays `undetermined` (#586).
- perfharness removes only the run directory it created, never the `-workdir`
  parent. Built binaries get `.exe` on Windows (#588).
- Incomplete activity evidence refuses age-based deletion. Cancellation after
  the final barrier no longer reaches the removal. Partial removals still
  report reclaimed and residual bytes. A post-removal measurement that is cut
  short by cancellation or its deadline, or is less complete than the
  pre-removal one, credits no bytes (#589).
- Every clean confirmation (final, per-item, guided, unified, APFS) returns on
  cancellation and reports pending targets as cancelled (#594).
- The installers keep the existing binary on every failure path. The Unix
  installer no longer leaves its temporary directory after a failed staged
  install on bash 4.4+ (#595).
- Explicit `--root` bounds the Codex retention inventory, and an odd regular
  file no longer hides later session directories (#597).

## [0.13.0] - 2026-10-06

### Added

- A single deletion safety gate (`internal/safedelete`), the only code allowed
  to call `os.RemoveAll`. Every removal, cleanup command, and `git worktree
  remove` refuses paths outside `$HOME`, protected locations and their
  ancestors (user content folders, `~/Library`, credentials, shell config,
  tool homes, agent stores and worktree containers, relocated `CODEX_HOME` /
  `AIBRIS_CODEX_HOMES` / `CLAUDE_CONFIG_DIR` homes), primary Git
  repositories, and Git metadata. An architecture test enforces it (#572).

- Grok CLI session stores (`~/.grok/sessions/<url-encoded cwd>/`) as
  `agent-state` with tool `grok`. An entry is orphaned only when its encoded
  name and every session's recorded `working_directory` agree and that
  directory is proven absent; disagreement, missing session context, or an
  unavailable volume leaves it undetermined. Cleanup keeps the usual
  `--agent-state-grace` floor and pre-deletion revalidation.
- The `npx` package cache (`<npm cache>/_npx`) as a rebuildable build cache.
- Private vulnerability reporting, with response targets in `SECURITY.md`.

### Changed

- Cleanup commands (`go clean`, `npm cache clean`, `uv cache clean`,
  `brew cleanup`) run with their cache location pinned to the scanned path
  (#572).
- Agent-state cleanup re-checks in-store activity against
  `--agent-state-grace` immediately before removal, so a session that
  resumes while the user confirms is kept (#578).
- Guided worktree review gathers Git evidence once and concurrently; with 12
  worktrees `clean --dry-run --guide` went from 13-19s to 3-9s (#573).
- Scan progress goes to stderr and prints only provider failures when stderr
  is not a terminal (#577).
- The scan summary shows each figure once in one aligned column: `found`,
  `reclaimable` (default clean estimate), `strippable`, `held back`, and
  `volume`; `next` lists each command with its size (#579).
- README leads with what aibris does; install trust and artifact
  verification moved to `docs/INSTALL.md`; `AGENTS.md` is in English with a
  product direction and `CLAUDE.md` links to it (#575).
- Build and Python caches come from one catalog that follows each tool's
  platform defaults. `UV_CACHE_DIR` is honored when the directory carries
  uv's `CACHEDIR.TAG`; other override variables are not, because an
  unmarked override cannot be told apart from an ordinary directory (#576).

### Fixed

- The pip cache is found at `~/Library/Caches/pip` on macOS (falling back to
  the XDG location) and `%LOCALAPPDATA%\pip\Cache` on Windows instead of
  always `~/.cache/pip` (#576).
- `clean --age` help states that guided worktree review defaults to 3d
  (#577).

## [0.12.3] - 2026-10-05

### Fixed

- `clean --strip` could remove files outside the worktree. A symlinked
  `android/` or `ios/` directory made the scan inventory `android/build`
  through the symlink, and strip deleted the external directory; a stale or
  edited inventory could also strip a sibling worktree's subtree or a
  git-ignored non-regenerable directory. Strip now re-authorizes each subtree
  at the mutation boundary (clean path strictly inside the unit, still
  produced by the inventory rules, no symlinks on the way, unchanged identity)
  and removes it through an `os.Root` opened on the unit; the scan inventory
  no longer follows symlinks (#569).
- Windows worktree path identity and blocked-alias keys stay consistent
  (#564).

### Changed

- Development: `make check` (gofmt, `go mod tidy -diff`, vet, staticcheck,
  govulncheck, shellcheck) runs as a CI job; tests are faster on macOS and no
  longer flaky under load; refactor-hostile source-layout tests were removed
  (#565, #566, #567, #570).

## [0.12.2] - 2026-09-22

### Added

- Native PowerShell installer (`install.ps1`) for Windows that downloads,
  verifies SHA-256, and installs the Windows zip into a user prefix
  (`$env:LOCALAPPDATA\Programs\aibris` by default) without requiring Bash or
  administrator privileges. Supports version pinning, custom install paths,
  and preserves existing binaries on error.
- Windows path canonicalization: case-insensitive path comparison (lowercase
  normalization) enables proper worktree discovery and recorded-cwd
  classification on Windows filesystems while maintaining exact
  case-sensitivity on Unix.
- First-use reproduction fixtures for native Windows workflows, covering
  isolated `USERPROFILE`, `HOME`, cache, and temporary-directory variables,
  and Windows-specific path comparison behavior.
- Scan-to-dry-run classification contract tests verify that scan
  classifications (active/orphaned/live/undetermined) flow correctly to
  dry-run plans with proper protected/reviewable/skipped decision mapping.
- WINDOWS.md quick start section documenting the install→scan→preview workflow
  with PowerShell examples.

### Fixed

- PowerShell test timeouts on `windows-safety` CI. Three install tests
  (`TestNativeInstallPowerShellDefaultDir`,
  `TestNativeInstallPowerShellChecksumMismatchPreservesExisting`,
  `TestNativeInstallPowerShellLockedBinaryPreserved`) were timing out after
  ~30s due to sourcing the entire install.ps1 script. Tests now inline logic
  and add network timeouts to complete reliably.

## [0.12.1] - 2026-09-21

### Added

- Worktree convention fallback also matches `*-worktree` and `*-worktrees`
  containers such as `proj-manager-worktrees`.
- After a valid linked worktree is found, scan reads that repository's
  `.git/worktrees/*/gitdir` files and inventories sibling checkouts under the
  scan roots. The checkout `.git` pointer must resolve back to that admin
  entry. The primary checkout, missing/prunable paths, stale reused
  checkouts, paths outside roots, and members of an already-visited owner
  are skipped. Sibling rows may carry reason
  `linked sibling of a discovered worktree`.
- `clean --protect-path` is a repeatable clean-only pin. A nested checkout
  under a worktree outer owner protects that owner from delete and strip;
  the owner stays in the plan as protected (`live nested path protected` /
  `protect_path`). Scan inventory and `--exclude` discovery-hide matching
  are unchanged. Sibling cache paths are not auto-protected.
- `clean --json` reports `--protect-path` with an additive `protect_paths`
  object (`protected_count` / `scopes` / `rejected`) when pins were honored
  or rejected, including honored pins that matched zero inventory items.
  Rejected rows use the same `{pattern, source, reason}` shape as
  `exclusions.rejected`. Scan JSON is unchanged; `schema_version` stays `1`.

### Changed

- Repository layout: `ROADMAP.md` and `SECURITY_AUDIT.md` live under `docs/`,
  black-box CLI/install/docs/Homebrew tests live in `test/`, and the empty
  `TODOS.md` file is gone.
- Same-package `cmd` helper extracts were folded back into their parent files,
  dropping the filename-pinning structure tests.
- Last-scan snapshot persistence and path identity live in `internal/scancache`.
  `cmd` keeps the CLI session (progress, reuse messages, live rescan).
- Codex session-activity index and cache live in `internal/codexactivity`.
  `cmd` keeps scan/guided recommendation display.
- Worktree activity enrichment (Codex sessions + HEAD reflog + scanner
  fallback) and Git cleanup-safety inspection live in `internal/worktree`.
  `cmd` keeps overlap filtering, receipts, and mutation orchestration.
- Local APFS snapshot listing and `tmutil` thinning live in `internal/apfs`.
  `cmd` keeps flag conflicts, confirmation, and human reporting.
- The aibris skill treats `scan --json` as the agent inventory and keeps
  `gh` / `git worktree list` / live cwd as follow-up checks. GitHub merge
  status must not promote local uniqueness to `recommended`.
- `clean --pressure` and automatic critical home-volume selection run
  `uv cache clean --force` so `archive-v0` is actually emptied. Default
  cleanup stays `uv cache clean`. A leftover command container still
  reports observed `residual_bytes` / `no_bytes_reclaimed` without
  inventing a full-size free; `physical_owner_present` remains success.
- Human `scan` names official-cache age relax when the default-clean estimate
  already includes it. Critical auto-relax is named as home-volume only;
  explicit `--pressure` keeps the all-volume wording. `age-blocked` then says
  the relaxed official caches are already in default, not still held by `--age`.
  `clean --json` plans record the same fact as additive `policy.relax_cache_age`.

### Fixed

- `clean --json --include-paths` now emits one argv per physical command
  target. Owner and leftover `exact` rows share the owner's command, so a uv
  leftover no longer keeps `uv cache clean` when the owner was rewritten to
  `uv cache clean --force` under `--pressure` or critical home-volume
  selection.
- `clean --json` honors `--exclude` and last-scan cache skip the same way as
  human `clean`. Dry-run plans and execute receipts emit an additive
  `exclusions` object (`excluded_count` / `scopes` / `rejected`) when
  exclusions were honored or rejected, and omit it when no exclusion
  configuration was present.
- Homebrew formula publish no longer fails after a successful tap push. The
  EXIT cleanup trap records temp paths before `publish_main` locals go out of
  scope, so `set -u` does not skip `brew-pour`.
- `clean --apfs-snapshots --force` repeats the bounded
  `tmutil thinlocalsnapshots` request (20 GiB, urgency 4) until remaining
  local snapshots are 0 or a pass does not change remaining count and
  home-volume free space. Dry-run still lists once and does not thin.

## [0.12.0] - 2026-08-30

### Added

- `clean --json` receipts include a path-free `post_clean` object with remaining
  home-volume used%/free/band and whether local APFS snapshot thinning is still
  recommended. Deleted owners are dropped from `post_clean` debris.
- Tagged releases publish an SPDX SBOM per archive and a GitHub artifact
  attestation. The Homebrew tap Formula is committed only after the GitHub
  release is public.

### Changed

- Guided cleanup no longer auto-selects worktree units whose HEAD still has
  content not in the local `origin/HEAD`. Squash-equivalent trees stay
  unpromoted. Uniqueness is a local Git probe and never calls GitHub.
- Worktree member classification no longer fail-closes an owner for an empty
  leftover sibling, or for the registered sidecar `.orca-worktree-trash`
  even when that sidecar has contents. Mixed valid/invalid Git markers still
  make the whole owner review-only `plain-dir`. Cleanup-unit discovery uses
  the same skip/fail-close rules so an occupied unknown no-`.git` sibling
  cannot keep a unit that scan classified as `plain-dir`.
- Command cleanup credits `freed_bytes = max(0, size_before − size_after)`
  measured with the scan estimator. Human output and JSON share that number.
  A leftover command container is success (`physical_owner_present`); zero
  reclaim is success with `no_bytes_reclaimed`. uv's full-cache argv is
  `uv cache clean`. remove-path that shrinks then fails is `partial` with
  remaining bytes.
- Go build-cache discovery uses process `$GOCACHE`, then the `go env -w` file
  (`$GOENV` or `UserConfigDir/go/env`), then `UserCacheDir/go-build` (Darwin
  `~/Library/Caches/go-build`, Windows `%LocalAppData%\go-build`, Linux
  `~/.cache/go-build`). A configured GOCACHE is reported only when it exists
  and is under requested roots; it does not fall back to UserCacheDir.
  Execution of `go clean -cache` refuses if the live path no longer matches
  the planned path. Last-scan cache schema is 10.
- Explicit `--root` is a hard scan boundary for worktree and ai-logs. Default
  `$HOME` scans still cover `$CODEX_HOME` / `$AIBRIS_CODEX_HOMES`. An explicit
  root that does not cover a configured Codex home emits one warning and does
  not silently widen. A `--root` that is itself a valid worktree outer owner is
  discovered as that one unit.
- Human `scan` summary now leads with found size, the largest reclaim path
  among default / strip / pressure when that path is larger than default, and
  home-volume used% / free bytes / band. JSON `volume.band` `low` still means
  ≥85% used; the human word for that band is `tight`.
- Classic `clean --dry-run` target rows print largest-first. Prepared
  execution order, JSON `clean_plan` order, and guided review order are
  unchanged.
- Successful `clean --apfs-snapshots` now reprints remaining snapshot count
  and home-volume used% / free / band without running a full scan. Dry-run
  still only prints the plan. A volume re-read failure is a non-fatal warning.
- `scan` `next` review-only worktrees now include count and size and say they
  are not a `clean` / `--strip` target. Inspect mixed or missing `.git`
  markers in the owner directories; `plain-dir` stays non-cleanable.
- APFS remaining-list and home-volume warnings are status-only. They no
  longer print a home path or tmutil snapshot identifiers. `formatTMUtilError`
  drops snapshot listing lines.
- Human `scan` `--pressure` headline and hint use home-volume debris only.
  Explicit `clean --pressure` still relaxes official caches on every volume.
- Human `scan` lists `--pressure` when it beats home-volume default clean,
  even if other volumes have a larger default-cleanable total. The `default
  delete` row stays the all-volume estimate.

### Fixed

- Scan inventory counts nested worktree members under one outer owner once in
  physical totals. Evidence rows remain, each with a document-local
  `physical_target_id` (`target-N`). `summary.total_size` is still the row
  sum; `physical_unit_count` / `physical_total_bytes` (also on by-category
  and by-tool) feed the human headline and volume debris and match clean-plan
  physical totals for the same fixture.

## [0.11.1] - 2026-08-18

### Added

- macOS install now recommends `brew install sungjunlee/tap/aibris` from a
  maintained Formula. `install.sh` remains the checksummed Homebrew-free path.
- The Homebrew formula installs bash/zsh/fish completions and man pages into
  the Homebrew prefix.

## [0.11.0] - 2026-08-17

### Changed

- Guided worktree review admits units from every agent tool, not only Codex.
  The 2026-07-26 coverage audit found the audited home's largest worktree was
  a 1.5 GB claude unit idle 93 days that no default path could reach: the
  classic route protects it as active, and guided review skipped it because
  admission was keyed on the tool rather than on the Git evidence every
  worktree carries. `--guide` no longer implies `--tool codex` — it still
  implies `--category worktree`, but leaves the tool filter empty, and
  `--tool` still narrows when passed.
- A registered session-activity reader exists only for Codex. Units from any
  other tool now report `not-registered`, which is distinct from an outage:
  there is no reader to fail, so a missing reader no longer hard-locks the
  unit out of review. A registered reader that exists and failed still does.
  Such a unit is reviewable with the new `activity_source_not_registered`
  reason and is never recommended automatically, because idleness resting on
  HEAD reflog and scanner mtime alone does not justify a recommendation.
- The 6-hour recent-activity hard lock now applies to every tool. HEAD reflog
  and scanner metadata date any worktree, so a unit touched inside the window
  stays locked whether or not its tool has a registered reader. Every other
  existing hard lock is unchanged: working-directory containment, dirty or
  untracked members, unreadable Git evidence, and a detached HEAD unreachable
  from a named ref.

### Added

- `aibris clean --strip` removes regenerable subtrees (`node_modules`,
  Android/iOS build output and dependency caches) from worktree units that
  deletion protects (active-worktree protection or minimum-age retention),
  recovering space without deleting the unit, its branch, or any uncommitted
  work. Strippable subtrees are inventoried per detected project type at
  fixed known-relative positions only (never recursive discovery), and a
  subtree is skipped unless Git proves it holds no tracked-modified and no
  non-ignored files; after stripping, the checkout's HEAD and visible Git
  state are re-verified. `aibris scan` (and `scan --json`) now reports these
  bytes separately from deletable size via `strippable_bytes`,
  `strippable_paths`, and the summary `total_strippable_bytes` /
  per-category/per-tool `strippable_bytes` fields, so protected worktrees no
  longer read as unrecoverable. Strip eligibility is a separate disposition
  from deletion eligibility: a strip-eligible unit is never selected for
  deletion by that eligibility, and existing deletion behavior is unchanged.
  A unit holding the current working directory is refused, matching the hard
  lock deletion already applies: the Git proof covers the checkout's content,
  but not a dev server or build reading those files from inside the unit. The
  refusal is reported in the strip plan with its reclaimable bytes rather
  than dropped, and it is re-derived at the mutation boundary so a target
  arriving from a reused scan cache cannot bypass it.

- `aibris scan --root` accepts the resolved system temp dir
  (`os.TempDir()` / `TMPDIR`) as an explicit opt-in root outside `$HOME`;
  every other root outside `$HOME` is still rejected. A unit discovered under
  such a root surfaces only with per-unit ownership proof: the current user
  owns the path and an agent-state store records a working directory
  referencing it, and each proven row carries that owning-agent evidence
  (`source`, `project`, and `reason`). Default scan and clean are unchanged:
  the temp dir never joins the default roots, and clean still refuses every
  path outside `$HOME`.
- `aibris clean --receipt-file <path>` writes the versioned `clean_receipt`
  execution document to a file. It makes guided execution machine-readable
  while stdout stays the human review surface, and on the `--json` route it
  writes the same bytes printed on stdout. Redaction is unchanged
  (`--include-paths` is now accepted together with `--receipt-file`), the file
  is written owner-only, and receipt status still agrees with exit status
  except when the sink itself cannot be written, which exits non-zero without
  ever meaning the deletion failed. It
  requires an execution run: `--dry-run` and the classic human route are
  refused, and non-dry-run `clean --json --guide` stays rejected. A target
  declined at a guided `--interactive` prompt is reported the way
  `--json --interactive` reports it — `skipped`, not requested, reason
  `not_confirmed` — so a declined target changes neither the receipt status nor
  the run's exit status. No existing flag, field, default, or exit behavior
  changes.
- `aibris clean --agent-state-grace <duration>` sets the minimum idle age an
  orphaned `agent-state` entry must reach before it joins the default
  selection. It defaults to `24h`, `0` disables the floor, and negative values
  are refused. It is independent of `--age`, which still does not apply to
  `agent-state`.
- The clean-plan JSON `policy` object carries the new `agent_state_grace`
  field, rendered by the same age display as `minimum_age` (the `24h` default
  is emitted as `"1d"`, and `0` as `"0d"`).
- The new `agent_state_min_idle_age` reason code marks a proof-classified
  orphaned entry held by that floor.
- A classic (`--no-guide`) plan can now carry `policy_decision: "reviewable"`,
  which was previously reachable only on the guided route. It means "not
  selected by default" on either route.
- `AIBRIS_CODEX_HOMES` lists extra Codex homes as a PATH-style list of
  absolute paths. The `ai-logs` and `worktree` scan surfaces report each
  extra home's store separately, attributed by path (`codex-logs-2`,
  `codex-archived-2`, ... rows and `.codex`-sourced worktree containers).
  The retention inventory still covers only the primary Codex home.

### Changed

- Every Codex surface now honors the Codex CLI's `CODEX_HOME` override
  instead of hardcoding `~/.codex`: the `codex-sessions` retention root, the
  `ai-logs` adapter's `codex-logs`/`codex-archived` candidates, the
  registered `.codex` worktree container, and the Codex activity session
  roots all resolve through the Codex home. A Codex home outside the scan
  roots is still covered, so an overridden home (sandboxed runtimes, CI
  images) is reported instead of silently filtered. Without `CODEX_HOME`,
  behavior is unchanged (`~/.codex`).
- The stable default selection of orphaned `agent-state` now waits for a
  minimum 24-hour idle grace. Classification remains proof-based from every
  usable recorded working directory being absent, and `--age` still does not
  apply. An entry
  inside the grace window stays visible as non-selected plan evidence but never
  enters the selection candidate set, so it is not offered as a toggleable row
  under `--interactive`, in the guided unified review, or through JSON
  execution; cleaning it means rerunning with a shorter or zero
  `--agent-state-grace`, or waiting for the floor to elapse. To restore the previous immediate-selection
  behavior, pass `--agent-state-grace 0`.
- Agent-state idle age is now measured from the newest modification found
  anywhere inside a project store rather than the store directory's own mtime.
  A store directory's mtime stops moving once a session appends to a file
  already inside it, so a session that started days ago and wrote a minute ago
  used to read as idle. Such an entry now correctly stays out of the default
  selection, and its `mod_time` in `scan --json` reports in-tree activity, as
  `build-cache` and `other-cache` rows already do. A reused last-scan cache is
  refused when an agent-state entry carries no recorded path mtime, the same
  guard the cache categories already had.
- `aibris scan`'s "default clean (estimate)" now applies the same 24-hour
  agent-state idle floor `clean` uses, so the figure no longer counts entries
  `clean` would refuse to select.

### Fixed

- Cache staleness is now judged from modification activity anywhere in the
  cache tree instead of the container directory's own mtime. A nested cache
  whose container ages past `--age` while the tree underneath is still being
  written to is no longer default-selected for removal.
- The age gate and the cleanup preflight now agree on that activity signal,
  while the scan-evidence tamper check reads the path's own mtime. The cleanup
  refresh only raises recorded activity, and the pre-mutation barrier
  re-derives it for selected targets immediately before removal rather than at
  plan preparation, so a cache that goes live while a confirmation prompt is
  open is still refused. An actively used cache is therefore refused by
  `minimum_age` rather than by an integrity error, while an idle cache whose
  newest in-tree mtime differs from its container is still cleaned, and the
  last-scan cache is written again for homes with active caches.
- A reused last-scan cache is refused when a cache-category entry carries no
  recorded path mtime, so a cache file that predates or omits that evidence
  can no longer quietly downgrade the activity signal for the rest of the run.
- A barrier age refusal now reports the `minimum_age` reason code on the JSON
  receipt target instead of the generic `execution_failed`, so automation can
  tell "the cache went live again, retry later" from a removal failure.
- Classic cleanup summaries now list review-only worktrees (`plain-dir`)
  beside active-protected units, so a mixed owner is not mistaken for a
  cleanable sibling.
- Guided review no longer uses leftover Codex-only branding now that every
  tool's worktrees are admitted.

### Added

- `aibris scan` reports host-volume pressure for the volume that contains
  `$HOME`: used percent, free bytes, and band (`ok` / `low` / `critical` at
  85% / 95%). `scan --json` adds an optional top-level `volume` object.
  `schema_version` stays `1`. The volume `id` is a filesystem type plus a
  hashed device token; it is not a mount path and does not include a
  username. Debris on another device is not counted toward the home-volume
  figure. Volume pressure never deletes anything.
- `aibris clean --pressure` selects official regenerable caches
  (`build-cache`, `other-cache`) younger than `--age`. The same relaxation
  happens automatically when the home volume is in the critical band. Worktree,
  agent-state, and `--risky` categories keep their existing gates. Automatic
  critical mode relaxes only caches on the home volume; explicit `--pressure`
  applies to every official cache. Dry-run policy shows `pressure=caches`, and
  pressure-selected rows use reason `volume_pressure` /
  "selected because of volume pressure".
- `aibris clean --apfs-snapshots` is an opt-in macOS path that asks
  `tmutil thinlocalsnapshots` to reclaim local APFS snapshot space. It is
  never the default and never runs as part of ordinary clean.
- Registered worktree containers classify two-level members at
  `<owner>/<leaf>/<checkout>/.git`. Convention fallback stays one-level.
  Mixed or missing markers under one physical owner still fail closed as
  one review-only `plain-dir`.
- `clean --strip` also inventories Python venv trees, Flutter/Dart build
  output, and one-level nested `node_modules`. Multiple two-level checkouts
  that share one owner path merge their strip inventories before dedup.
- Official cache discovery now includes Homebrew, Xcode DerivedData, and
  Dart analysis (`.dartServer`) caches, still under the existing safe-path
  prefixes.
- `install.sh` stamps `aibris version main-<shortsha>` when installing from
  `main`, documents the zsh `fpath` gap for per-user completions, and prints
  a one-line hint when that directory is not already on the configured
  `fpath`. The installer never edits shell rc files.

## [0.10.0] - 2026-08-09

### Added

- `aibris clean --dry-run --json` now emits a versioned, path-redacted
  `clean_plan` with containment-normalized physical targets, logical evidence
  rows, policy decisions, and complete scan evidence. `--include-paths` is an
  explicit opt-in for paths, projects, and cleanup commands.
- Non-dry-run `aibris clean --json --force` and `--interactive` now emit a
  versioned, path-redacted `clean_receipt` for the plan executed by that same
  process. Receipts report requested, removed, partial, failed, cancelled, and
  owner-verified freed-byte outcomes; plans and receipts are never replayable
  execution inputs.
- A documented [0.x compatibility and deprecation policy](docs/COMPATIBILITY.md)
  now defines stable CLI and JSON surfaces, migration-note requirements,
  schema-version behavior, and the minimum support window for deprecated
  aliases without implying a v1.0 schedule.

### Changed

- JSON execution is explicitly classic-route only: it requires `--force` or
  `--interactive`, and rejects `--guide` before scan or mutation. Guided JSON
  remains available for dry-run planning.

### Fixed

- Active-worktree receipt accounting now credits freed bytes only after a
  mutation was actually attempted and the physical owner is verified absent.
- HOME-dependent test fixtures are hermetic on Windows, including user and
  cache-home discovery, and CI exercises that contract on `windows-latest`.

### Added

- `scan` and `clean` accept repeatable `--exclude` paths or glob patterns that
  hide private, slow, or intentionally retained trees from discovery. Patterns
  are only honored when they resolve inside the approved scan roots; escaping
  patterns (`..` traversal, absolute paths elsewhere, symlinks pointing
  outside) are rejected and reported. Persistent exclusions live in
  `$XDG_CONFIG_HOME/aibris/ignore` (falling back to `~/.config/aibris/ignore`)
  and in repo-local `.aibris-ignore` files directly under scan roots.
  Exclusions affect discovery only: they remove items from scan results and
  diagnostics (`excluded_by_user`, `excluded_scopes`, `rejected_excludes` in
  the JSON output) and never broaden cleanup authorization. Defaults are
  unchanged without exclusion configuration.

## [0.9.0] - 2026-08-08

### Added

- The default guided cleanup route now presents guided Codex worktree choices
  and eligible classic categories in one unified cleanup review. Mixed plans
  share one selection state, one overlap-normalized set of physical targets,
  and one dry-run, validation, confirmation, execution, and receipt contract.

### Changed

- Guided cleanup no longer completes a worktree review and then hands its
  selection to a separate classic audit. Selected guided parents and classic
  candidates are merged before the combined review; nested candidates covered
  by a selected parent remain visible as evidence but are neither counted nor
  scheduled as a second physical mutation.
- Compatibility routes are unchanged: `--no-guide` and explicit cleanup
  selectors keep the classic audit/executor contract, non-TTY input accepts the
  current defaults, and `q` still aborts the whole guided flow.

### Fixed

- Scan-cache writes now record the identity of the concrete scanner provider
  set that produced the inventory. Results from a custom provider registry can
  no longer be stamped with the default registry identity and later reused as
  default cleanup authority; identity mismatches safely fall back to a live
  scan.
- Cached unified plans now preserve the cache's original evidence timestamp
  through review and confirmation, and revalidate it after final or per-item
  prompts. A cache that expires while the user is reviewing can no longer
  authorize a later mutation.

### Safety

- A reviewable, unselected worktree is never promoted to selected merely
  because it contains a selected classic candidate such as `node_modules`.
  The worktree remains retained and the nested candidate is treated as its own
  physical owner.
- Protected/locked rows remain unselectable and hard-lock their physical
  component. Before mutation, unified plans reject partial or expired scan
  evidence, then use the existing overlap checks, Git-aware worktree preflight,
  mutation-time revalidation, and receipt accounting. `--force` still skips
  only the final confirmation and never bypasses a hard safety check.
- Representative-home and sanitized real-home dogfood exercised mixed caches,
  dependencies, orphaned and active worktrees, and agent state through the
  unified dry-run path. Both runs completed without deleting user data; see
  `docs/DOGFOOD.md`.

## [0.8.5] - 2026-08-06

### Added

- `aibris scan` now emits a **read-only protected-content retention
  inventory**: protected Codex session files under `~/.codex/sessions` are
  aggregated by UTC month into a top-level `retention` JSON object (also shown
  in human output) with per-bucket unit/member counts, apparent bytes, and
  orphan statistics derived from proven-absent recorded working directories.
  The inventory is non-authorizing: it never creates cleanup candidates,
  never selects or mutates members, and its partial state never blocks
  ordinary clean. The execution layer (selector, manifest, executor) stays
  parked. See `docs/PROTECTED_RETENTION.md` and `docs/JSON_SCHEMA.md`.

### Changed

- The last-scan cache is now written atomically (temp file + rename), so an
  interrupted scan cannot leave a partially written cache that a later `clean`
  would misread.
- Agent-state overlap accounting now derives fingerprint roots from the
  provider registry instead of a hardcoded list, keeping the containment
  component consistent when the provider set changes.
- Public docs reframe the product boundary: aibris's subject is agent state
  stores (worktrees, session stores, recorded-cwd agent state); generic build
  debris (`node_modules`, build caches) is complementary coverage that keeps
  `scan` a complete picture. See the README, `docs/SPEC.md` non-goals,
  `docs/CATEGORY.md` content kinds, and `ROADMAP.md`.

### Safety

- Retention inventory rows never enter `summary`, `total_*`, or cleanup
  eligibility; no member path, session identifier, or transcript content
  appears in the projection or its diagnostics; retention never authorizes
  cleanup.

## [0.8.4] - 2026-08-04

### Added

- `aibris scan --json` output is now versioned. It emits a top-level
  `schema_version` (`1` today) and a canonical `items` array representing
  every debris category. The historical `worktrees` field is retained as a
  documented 0.x compatibility alias that mirrors `items` exactly, so existing
  consumers keep working. See `docs/JSON_SCHEMA.md`.
- A Windows support contract is now documented (`docs/WINDOWS.md`) and
  enforced: the release workflow requires every curated release notes file to
  contain a non-empty `## Windows status` section. Windows archives remain
  experimental.

## [0.8.3] - 2026-08-03

### Changed

- Claude and Cursor agent-state scans now size every project-store entry with
  one batched `du` call instead of one directory walk per entry, matching the
  existing `node_modules` and worktree sizing path. On Unix the reported
  agent-state sizes are now physical (block-rounded) bytes, consistent with
  those categories; item counts and classifications are unchanged, and Windows
  keeps the walk-based fallback.

### Fixed

- `scan`'s `default clean` figure now applies the same existence filtering and
  target normalization that `clean` applies before planning, so an eligible
  target nested inside another eligible target (for example `node_modules`
  inside an orphaned worktree) is counted once instead of twice, and targets
  removed between scan and clean stay excluded in both commands. The figure is
  relabelled `default clean (estimate)` because clean-time safety protections
  (git safety, overlap safety, scan-evidence filtering, physical owner checks)
  can still shrink the final plan; `aibris clean --dry-run` shows the exact
  plan.

## [0.8.2] - 2026-08-01

### Changed

- `clean` now runs the expensive full agent-state re-scan once per execution
  batch instead of once per cleanup target, and shares it across all targets.
  Cleaning many small orphaned agent-state entries no longer re-walks
  `~/.claude/projects` and `~/.cursor/projects` (parsing every session record
  and estimating every directory size) for each target. The cached scan is
  invalidated before each mutation whenever the set of agent-state entries
  changes (an entry added, removed, or renamed), so a newly created overlapping
  entry is still discovered and stays protected; entries already known to
  overlap a target remain revalidated live per target. A transient scan failure
  no longer blocks the rest of the batch.

## [0.8.1] - 2026-07-31

### Added

- Claude and Cursor project stores are now classified from every recorded
  working directory as `live`, `orphaned`, or `undetermined`. Proven orphaned
  state can be cleaned without an age gate; ambiguous or live state stays
  protected.
- Mixed-category cleanup now uses one unified physical-owner plan and review,
  preserving nested evidence and reporting each physical target's bytes once.
- Registered worktree discovery now covers Codex, Relay, GStack, and
  Superpowers containers alongside the bounded `$HOME` convention fallback.
- Windows CI now executes native recorded-cwd volume safety, compiled CLI
  contracts, command behavior, build, and vet checks. Windows release archives
  remain experimental and use manual installation.

### Changed

- Last-scan cache reuse now also requires a deterministic identity of the
  concrete provider membership. Legacy or mismatched snapshots visibly fall
  back to a live scan. The explicit cache revision remains the compatibility
  axis for behavior changes inside unchanged provider implementations.
- Cursor project-store entries under `~/.cursor/projects` now use the
  `agent-state` category and recorded `workspacePath=` classification instead
  of the risky `ai-logs` category. `--category ai-logs` no longer selects these
  entries; `--category agent-state` does. Windsurf and the generic AI log
  provider remain in `ai-logs`.
- Guided cleanup now continues into the classic audit, so an empty Codex
  selection cannot hide eligible dependencies, caches, orphaned worktrees, or
  agent state.
- Partial provider scans remain visible but exit non-zero, invalidate cached
  cleanup authority, and cannot produce a deletion plan.
- `clean --help`, selector values, low-age warnings, and guided terminology now
  describe the enforced safety policy and distinguish selected, reviewable,
  protected, and locked items.

### Fixed

- Fresh scan-cache entries are no longer trusted solely because their paths
  still exist. Cleanup rechecks filesystem identity, type, modification time,
  and age before selection and again at the mutation boundary.
- Overlapping discovery rows no longer double-count projected or reclaimed
  bytes, and protected nested agent state blocks its whole physical cleanup
  component.
- Compiled CLI contracts now cover stdout, stderr, prompts, cancellation, exit
  status, destructive isolation, and Windows executable naming.

### Safety

- Agent-state cleanup now refuses an individual item when its tool has no
  registered pre-deletion revalidator, while continuing to process unrelated
  items in the same run.
- Orphaned Cursor agent-state is cleanable by default without an age gate.
  Live and undetermined entries remain protected even with `--risky --force`,
  and cleanup revalidates the recorded workspace immediately before deletion.
- Cursor `workspacePath=` values preserve interior whitespace by reading the
  remainder of the assignment and trimming only surrounding whitespace. A
  missing value with interior whitespace is ambiguous and therefore
  undetermined, so it is never cleaned by default.
- Cursor entries consider every distinct workspace path recorded in
  `worker.log`. Any existing path makes the entry live, while orphaned requires
  every recorded path to be absent, so a store with a live recorded workspace
  is not deleted by default.
- An unterminated final `workspacePath=` line in `worker.log` is unverifiable
  and makes the entry undetermined rather than eligible for default cleanup. A
  complete earlier record for an existing path still makes the entry live.
- On Unix, Claude and Cursor entries are undetermined when the nearest existing
  ancestor of a recorded working directory is a filesystem boundary, so an
  unavailable tree is not deleted as though it were orphaned. An unmounted
  mountpoint inside `$HOME` is indistinguishable from an ordinary empty
  directory and is not detected.
- Windows uses `GetVolumePathNameW` to detect the same recorded-cwd volume
  boundary. A boundary or API failure is `undetermined` and remains protected.
- Every nested agent-state obligation is re-derived immediately before its
  physical owner mutates. Classification drift or new protected overlap keeps
  the complete component intact.

## [0.8.0] - 2026-07-13

### Added

- Guided cleanup now groups nested Git members into one physical cleanup unit,
  uses canonical repository identity for retention, and combines metadata-only
  Codex session, reflog, and filesystem fallback activity evidence.
- Git-aware active worktree removal preflights every member, preserves branch
  refs, cleans parent worktree metadata, and reports partial failures without
  overstating reclaimed bytes.

### Changed

- Cleanup recommendations now apply independent recent-activity, per-repository
  retention, idle-age, and size policies; protected-only Codex pressure still
  opens guided review with nothing preselected.
- Missing or gone upstream state is explanatory rather than a hard lock when a
  named ref makes the commit recoverable.

### Safety

- Dirty, unreadable, recently active, current-directory, and unreferenced
  detached worktrees remain locked. `--force` skips only final confirmation and
  never forces Git worktree removal or bypasses hard-safety checks.
- Controlled dogfood limited the live `$HOME` exercise to read-only inspection
  and dry-run planning, then verified branch-preserving removal with a
  disposable linked worktree under a temporary `HOME`.
- Cleanup documentation now keeps approved selectors, roots, age, routing, and
  safety flags identical between preview and execution, removing only
  `--dry-run` after approval.

## [0.7.0] - 2026-07-10

### Added

- Guided Codex worktree cleanup now has a checklist selection model for
  terminal use, separating recommended, reviewable, and locked rows.
- The guide shows projected freed space from normalized selected targets, so
  overlapping selections preview the same size the cleaner will act on.
- Age threshold commands in the guided flow can replan recommendations while
  preserving user deselect overrides where safety policy still allows them.

### Changed

- Low-risk recommendations remain selected by default, while hard-safety rows
  stay visible as locked rows and cannot be selected.
- Non-TTY and piped usage keep the line-oriented text fallback, including
  checkbox markers, locked-row markers, blank-input accept, abort, and dry-run
  no-delete behavior.
- Real deletion still exits the guide through the existing dry-run preview and
  final confirmation path unless the user explicitly passes `--force`.

## [0.6.1] - 2026-07-10

### Changed

- `clean` and `clean --dry-run` now open guided Codex worktree review by
  default when no classic cleanup selector is supplied and useful guided
  recommendations exist.
- `--no-guide` keeps the classic cleanup audit/executor route for scripts,
  explicit cleanup workflows, and users who do not want guided review.
- README, spec, skill workflow, and dogfood notes now present
  `aibris clean --dry-run` as the natural first cleanup preview.

## [0.6.0] - 2026-07-07

### Added

- `clean --guide` for guided Codex worktree cleanup. The guide defaults
  low-risk active Codex worktrees to selected, shows protected rows, supports
  number toggles and abort, and hands the final selection to the normal dry-run
  clean plan before deletion.
- Codex session activity indexing from metadata only, using session timestamps
  and working directories without reading conversation bodies.
- Conservative guided cleanup git safety checks for dirty worktrees, unpushed
  commits, unknown upstream comparisons, and the current working directory.
- Real local guided dry-run dogfood evidence in `docs/DOGFOOD.md`.

### Changed

- `skills/aibris/SKILL.md` now routes active Codex worktree bloat to
  `aibris clean --guide --dry-run` while preserving dry-run-before-delete
  rules.
- Guided cleanup planning now combines target deduplication, nested overlap
  protection, project freshness, activity signals, size thresholds, and git
  safety before recommending cleanup rows.

## [0.5.1] - 2026-06-26

### Changed

- HOME-wide scans now batch worktree and `node_modules` size estimation on Unix
  with `du -sk`, while retaining the Go walker as a fallback.
- Provider scan parallelism is tuned to reduce disk I/O contention during large
  HOME scans.

### Fixed

- Real HOME dogfood scan latency improved from 178.55s to 78.32s on the
  measured machine.

## [0.5.0] - 2026-06-25

### Added

- Worktree discovery now follows `$HOME` worktree directory conventions instead
  of relying on a fixed tool list, so hidden owners such as `.relay`,
  `.codex`, `.claude`, and future local tools can be detected when they expose
  `worktrees`, `worktree`, `worktree-*`, or `worktrees-*` roots.
- `scan --json` now includes a path-derived `source` field for worktree items,
  such as `.codex`, `.relay`, `.claude`, or `project-local`.
- `scan` and zero-candidate `clean` output now explain protected active
  worktrees, age-blocked items, risky items, and category/tool-filtered items.

### Changed

- Generic worktrees are now cleanable only after scanner validation proves they
  are active or orphaned Git worktrees under `$HOME`.
- Human-readable worktree names include the source owner for unknown tools,
  for example `.relay/1948review`.
- Worktree discovery is bounded to shallow scan-root containers to keep
  full-home scans practical.

### Fixed

- Cancelled worktree root scans now propagate the context error instead of
  allowing partial scan results to be treated as successful.

## [0.4.0] - 2026-06-14

### Added

- `clean` now shows scan progress before candidate filtering, so running
  cleanup without a prior scan no longer looks stalled.
- `scan` writes a short-lived last-scan snapshot, and `clean` reuses it for
  5 minutes when roots, cache revision, and freshness match.
- `clean` re-checks cached target paths before presenting or deleting them.

### Changed

- `clean --dry-run` and delete confirmation now share the same target plan
  renderer with category, size, project, age/status, path, and action.
- Target lists now use explicit `global` or `-` labels instead of ambiguous
  `?` placeholders.
- README now describes the tool's cleanup targets and scan-to-clean loop more
  directly.

### Fixed

- Long deletions now print per-item start progress before slow remove or
  cleanup-command work.
- Future-dated, stale, schema-mismatched, or root-mismatched scan snapshots are
  ignored and fall back to a live scan.

## [0.3.4] - 2026-06-06

### Fixed

- Installer now runs correctly when executed from stdin via `curl ... | bash`.
  The `0.3.3` installer guard could fail under `set -u` with
  `BASH_SOURCE[0]: unbound variable`.

## [0.3.3] - 2026-06-06

### Changed

- Installer now defaults to `~/.local/bin` so normal installs do not require
  administrator privileges.
- Installer only falls back to `sudo` for explicitly requested prefixes, such
  as `--prefix /usr/local/bin`.
- Installer prints shell-specific PATH guidance when the install directory is
  not currently available on `PATH`.
- `make install` now honors `PREFIX`, defaulting to `~/.local/bin`.

## [0.3.2] - 2026-06-06

### Added

- Human-readable `scan` now runs providers with bounded parallelism and shows
  interactive spinner progress on terminals.
- `clean` confirmation now prints a target plan with category, size, project,
  age/status, path, and cleanup command before asking for approval.
- Test coverage for spinner output and deterministic provider concurrency.

### Fixed

- `node_modules` entries found under workspace-style roots are now accepted by
  cleanup path safety validation instead of being rejected as unsafe.

## [0.3.1] - 2026-06-03

### Changed

- Installer now prefers GitHub `releases/latest/download` URLs for latest
  binaries and no longer falls back to source builds unless `main` is requested.
- GoReleaser archive names are stable across versions for API-free latest
  downloads.

## [0.3.0] - 2026-06-01

### Added

- `--age` now accepts human values such as `7d`, `2w`, `1mo`, and `1y`.
- `install.sh` for Homebrew-free installation from GitHub Releases or `main`.
- Unified `WorktreeAdapter` for Codex, Claude, and generic AI worktree discovery.
- Worktree health detection (`active`, `orphaned`, `plain-dir`).
- JSON schema documentation for `scan --json`.
- Security audit documentation.

### Changed

- README and project docs now focus on AI coding workflow debris.
- GoReleaser config updated for current v2 keys.
- GitHub Actions updated to current Node 24-compatible actions.
- Directory size estimation uses a bounded worker-pool walker.

### Fixed

- Symlink-aware cleanup path validation.
- Default scanner test no longer scans the real home directory.
- CI no longer depends on a Go-version-incompatible golangci-lint binary.

## [0.2.0] - 2026-05-25

### Added

- `--version` flag showing version 0.2.0
- `--force` / `-f` flag to skip confirmation prompt
- Confirmation prompt before deletion (unless `--force` or `--dry-run`)
- `--age <1h` warning for very short age values
- Signal handling (Ctrl+C) via `signal.NotifyContext` for graceful cancellation
- Context propagation to `estimateDirSize` for responsive cancellation during large scans
- MIT LICENSE file
- CHANGELOG.md
- CONTRIBUTING.md and community health files

### Changed

- `containsTool` now returns `false` for empty list (caller handles all-match logic)
- `FormatSize` has bounds check for extremely large sizes
- `DryRun` uses human-friendly age format (`today`/`Nd ago`) instead of raw Go duration
- `interactiveClean` uses `bufio.Scanner` instead of `fmt.Scanln` for robust input handling
- Root command `Short`/`Long` updated to reflect full scope (caches, node_modules, logs)
- `clean --help` lists all valid categories and tools
- `Execute` accumulates errors (returns partial failure info)
- No-result messages updated ("No items to clean", "No AI tool debris found")

### Fixed

- README: `aibris prune` → `aibris clean`, duration examples clarified
- README expanded with English, features, safety section, usage examples
- `containsTool` no longer conflates "contains" with "match all"

## [0.1.0] - initial

- scan and clean commands
- 7 adapters: codex, claude, cursor, ai-logs, node_modules, build-cache, pip-cache
- age filtering, category filtering, tool filtering
- --dry-run, --interactive, --risky, --json modes
