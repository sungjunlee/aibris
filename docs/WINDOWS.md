# Windows support

Windows archives are **experimental**. This document is the support contract
for native Windows builds of aibris. It describes what the project tests today;
it is not a promise that every adapter or cache location works on Windows.

The project does not publish a minimum or supported Windows-version matrix.
`windows-latest` below means the current GitHub Actions runner image, not every
Windows release.

## Tested release surface

Pull-request CI uses an amd64 `windows-latest` runner to:

- build and run `aibris.exe`;
- exercise `--version`, `--help`, and an isolated `scan --json` without Bash;
- isolate `USERPROFILE`, `HOME`, cache, and temporary-directory variables;
- accept a scan root contained by that profile while rejecting a
  sibling-prefix root and a root outside the profile;
- verify that scan results do not escape the isolated profile;
- exercise the synthetic Windows agent-state cleanup route end to end: an
  orphaned Claude store is selected by a dry-run plan and removed by
  `clean --force`;
- exercise Windows recorded-CWD volume lookup and its fail-closed error path,
  keeping an undetermined store in place;
- reject reusable cleanup-target identities for Windows reparse points;
- skip catalog path-removal cache leaves that are a symlink or reparse point
  (Windows junction), preserving the leaf and referent at execution and using
  the existing `cache_leaf_symlink` reason code with zero selected bytes;
- test npm `_cacache` junctions in eligibility, JSON and human dry-run previews,
  and at the mutation boundary, using PowerShell junction fixtures that fail
  the test if creation fails;
- keep native Codex activity unavailable for a `sessions/` junction containing
  a recent session (`TestWindowsNativeActivityRejectsSessionsJunction`);
- keep a worktree locked when the Codex home itself is a junction, for session
  cwd values using either the target path or the home path
  (`TestWindowsNativeActivityHomeJunctionKeepsWorktreeLocked`);
- keep a worktree locked when an ancestor of the Codex home is a junction and
  a recent session cwd uses the target path, including a cache that still
  marks the home available (same test, `ancestor junction target cwd`);
- keep recent activity for a plain Codex home whose final path matches its
  canonical path (same test, `plain home recent session`);
- preserve protected junctions, their referents, and enclosing deletion owners,
  including a junction retargeted after the initial safety check; ordinary
  eligible children retain their removal policy (junction fixture creation
  failures fail the test);
- run the complete deletion-gate, path-identity, and HOME-isolation packages,
  reporting symlink-fixture skips when the runner lacks privilege;
- run the nested perfharness module tests; and
- exercise the real PowerShell installer in isolated subprocess fixtures with
  stub downloads and injected failures, rather than real release downloads.

Release CI reruns these jobs on the tag event's exact SHA before publication;
see [SPEC.md](SPEC.md#verification). A local non-Windows run does not establish
native Windows or PowerShell execution.

GoReleaser cross-builds zip archives for both Windows `amd64` and `arm64`, and
lists both in `checksums.txt`. The Windows runner builds and runs an amd64
executable from source. It does not natively run the arm64 archive, which
remains a cross-built experimental artifact.

Native Codex and Orca activity fail closed on store layout. Both `sessions/`
and `archived_sessions/` are checked with `Lstat` at Refresh and lookup. Only
`ErrNotExist` for the archive is allowed; `sessions/` must exist. Real directories
are accepted. Symlinks require successful directory `Stat` and a canonical
parent equal to the home. Dangling symlinks, non-directories, `ModeIrregular`
stores (including Windows junctions and mount-point reparse points), and other
`Lstat`/`Stat` errors keep `activity_evidence_unavailable`. This prevents a
relocated store that `WalkDir` does not descend from supplying zero activity.
A home that is itself a junction or other ModeIrregular reparse point stays unavailable.
On Windows, so does a home whose final path (`GetFinalPathNameByHandle`)
differs from its canonical path: a junction, mount point, or subst drive in
an ancestor is not `ModeIrregular` on the home, but session cwd values can
use the target path while the stores still look readable. A final-path
lookup failure stays unavailable. The comparison runs at refresh and lookup.

Native binaries are expected to be invoked directly from PowerShell or Command
Prompt. A Unix shell, Bash wrapper, or translated Unix path is not part of the
native runtime contract.

## Install on native Windows

### PowerShell installer

`install.ps1` is a native PowerShell installer that downloads and verifies
releases without requiring Bash or administrator privileges:

```powershell
# Download and run (latest version)
irm https://raw.githubusercontent.com/sungjunlee/aibris/refs/heads/main/install.ps1 | iex

# Or download the script and run locally
Invoke-WebRequest `
    -Uri "https://raw.githubusercontent.com/sungjunlee/aibris/refs/heads/main/install.ps1" `
    -OutFile "install.ps1"
.\install.ps1
.\install.ps1 -Version 0.12.1
.\install.ps1 -Prefix "$env:USERPROFILE\bin"
.\install.ps1 -AddToPath
```

The installer:
- Downloads the release archive and verifies its SHA-256 checksum against
  `checksums.txt`
- Downloads and extracts in a temporary directory, refuses replacement if the
  existing binary is locked, copies into a unique stage beside the destination,
  then replaces it with a same-volume native rename
- Preserves an existing installation on failed download, checksum verification,
  staging, or replacement, and if the binary is locked (in use); cleanup removes
  only the owned stage and temporary download directory
- Defaults to `$env:LOCALAPPDATA\Programs\aibris` (no admin required)
- Shows PATH setup guidance; add `-AddToPath` to update the user PATH automatically

Run `.\install.ps1 -Help` for all options.

### Manual installation

`install.sh` is a Unix/Bash installer and is unsupported on native Windows.
Install a release manually if the PowerShell installer is not suitable:

1. Open the release on
   [GitHub Releases](https://github.com/sungjunlee/aibris/releases).
2. Download `checksums.txt` and the zip matching the machine:
   `aibris_windows_amd64.zip` or `aibris_windows_arm64.zip`.
3. In PowerShell, verify that the archive's SHA-256 hash is exactly the value
   published in `checksums.txt`. For example, after replacing the version and
   architecture:

   ```powershell
   $version = "vX.Y.Z"
   $arch = "amd64" # or "arm64"
   $archive = "aibris_windows_${arch}.zip"
   $baseUrl = "https://github.com/sungjunlee/aibris/releases/download/$version"

   Invoke-WebRequest "$baseUrl/$archive" -OutFile $archive
   Invoke-WebRequest "$baseUrl/checksums.txt" -OutFile "checksums.txt"

   $pattern = '\s+' + [regex]::Escape($archive) + '$'
   $matches = @(Get-Content .\checksums.txt | Where-Object { $_ -match $pattern })
   if ($matches.Count -ne 1) {
       throw "Expected exactly one checksum for $archive"
   }
   $expected = ($matches[0] -split '\s+')[0]
   $actual = (Get-FileHash ".\$archive" -Algorithm SHA256).Hash
   if ($actual -ne $expected) {
       throw "SHA-256 mismatch for $archive"
   }
   ```

4. Extract the archive and place `aibris.exe` in a dedicated directory. The
   following example uses the current user's local application-data directory:

   ```powershell
   $installDir = Join-Path $env:LOCALAPPDATA "Programs\aibris"
   New-Item -ItemType Directory -Force $installDir | Out-Null
   Expand-Archive ".\$archive" -DestinationPath $installDir -Force
   ```

5. Add that directory to the user `PATH`, then open a new terminal. This
   PowerShell snippet updates the user `PATH` without requiring administrator
   privileges:

   ```powershell
   $userPath = [Environment]::GetEnvironmentVariable("Path", "User")
   $entries = @($userPath -split ';' | Where-Object { $_ })
   if ($entries -notcontains $installDir) {
       [Environment]::SetEnvironmentVariable(
           "Path",
           (($entries + $installDir) -join ';'),
           "User"
       )
   }
   $env:Path = "$installDir;$env:Path"
   aibris.exe --version
   ```

## Quick start on Windows

After installation, use these PowerShell commands to scan, preview, and clean:

```powershell
# 1. Verify installation
aibris.exe --version

# 2. Scan your profile for AI debris
aibris.exe scan

# 3. Preview cleanup plan (dry-run, safe)
aibris.exe clean --dry-run

# 4. Execute cleanup after reviewing the plan
aibris.exe clean
```

For machine-readable output, add `--json`:

```powershell
aibris.exe scan --json
aibris.exe clean --dry-run --json
```

Scan a specific directory under your profile:

```powershell
aibris.exe scan --root "$env:USERPROFILE\workspace"
aibris.exe clean --root "$env:USERPROFILE\.codex" --dry-run
```

## Paths and shells

Pass native absolute paths to `--root`. In PowerShell, write a profile-contained
root like this:

```powershell
aibris.exe scan --root "$env:USERPROFILE\workspace"
aibris.exe scan --root "$env:USERPROFILE\.codex" --json
```

In Command Prompt the corresponding environment expansion is
`%USERPROFILE%\workspace`.

aibris recognizes `~` and the Unix-style `~/...` form itself. It does not
recognize `~\...` as a portable `--root` form, so PowerShell examples use the
expanded `$env:USERPROFILE\...` absolute path. A root must exist, be a
directory, resolve inside the current user home, and not merely share its
string prefix. The only exception is the resolved system temp directory passed
explicitly as `--root`; default roots never include it.

WSL is a separate Unix environment. When installing and running aibris inside
WSL, use the Unix/Linux archive or `install.sh`, Linux home paths, and the Unix
instructions in the README. Those instructions do not describe native
`aibris.exe` behavior.

## Audited behavior and boundaries

The experimental Windows CI surface audits these behaviors:

- **Home containment:** default scans and explicit roots are constrained to
  the resolved user home. Cleanup performs its own containment and target
  checks before mutation.
- **`node_modules`:** recursive discovery under an accepted root is exercised
  with an isolated Windows profile. The normal directory-pruning and cleanup
  safety rules still apply.
- **Claude and Cursor agent state:** the implemented `.claude\projects` and
  `.cursor\projects` fixtures exercise recorded-CWD parsing and classification.
  Missing, unreadable, malformed, volume-ambiguous, or otherwise unverifiable
  evidence stays `undetermined` and is not cleaned. Native CI also exercises
  the end-to-end cleanup mutation route with the synthetic Claude orphan
  fixture: the dry-run plan selects the orphaned store, and `clean --force`
  removes it. A separate synthetic volume-ambiguity fixture confirms that an
  `undetermined` store stays in place under `clean --force`.
- **Cached cleanup evidence:** Windows file identity is checked again before
  reuse. Reparse-point targets do not receive a reusable cache identity, so an
  identity lookup error cannot authorize deletion.

Worktree discovery has narrower assurance. The implementation is built and
vetted on Windows, and its bounded registered-container, convention-discovery,
and Git-metadata rules are covered by the full cross-platform test suite on
Linux and macOS. Native Windows CI does not currently create real vendor
worktrees or claim that their on-disk layouts match those fixtures. Where a
candidate is found, it needs valid Git worktree metadata directly or one level
down. Registered containers also allow metadata two levels down. Active
worktrees are protected by default. Orphaned worktrees require
locally proven gitdir absence before they become reviewable cleanup candidates,
and `plain-dir` entries are never cleaned.

## Reproducing synthetic scenarios

Issue [#550](https://github.com/sungjunlee/aibris/issues/550) provides isolated
reproduction fixtures for Windows-specific scenarios. Native CI runs these
synthetic fixtures. They do not establish real vendor layouts; the agent-state
cleanup fixture exercises actual deletion only inside its synthetic profile:

1. **Synthetic Git linked worktrees:** `test/windows_worktree_fixtures_test.go`
   creates `.git` pointer files and `gitdir` references using Windows absolute
   paths, verifying that `active`, `orphaned`, and `plain-dir` classifications
   work with Windows path separators. These fixtures do NOT require a Git
   installation and do NOT claim to match real vendor worktree layouts.

2. **Agent-state end-to-end cleanup:** `test/windows_agent_state_e2e_test.go`
   creates synthetic Claude `session.jsonl` and Cursor `worker.log` files with
   Windows recorded-cwd paths and verifies classification. For an orphaned
   Claude store it also checks that a `clean --dry-run` plan selects the store
   and that `clean --force` removes it from the synthetic profile.

3. **Volume ambiguity:** The agent-state test includes a fixture with a
   network-share path to confirm that unverifiable volume IDs result in
   `undetermined` classification and that `clean --force` leaves the store in
   place.

To reproduce these scenarios locally on Windows:

```powershell
# Run Windows-specific worktree fixture tests
go test -v ./test -run '^TestWindowsLinkedWorktreeFixture$'
go test -v ./test -run '^TestWindowsOrphanedWorktreeFixture$'
go test -v ./test -run '^TestWindowsPlainDirWorktreeFixture$'

# Run Windows-specific agent-state fixture tests
go test -v ./test -run '^TestWindowsClaudeAgentStateFixture$'
go test -v ./test -run '^TestWindowsCursorAgentStateFixture$'
go test -v ./test -run '^TestWindowsAgentStateCleanupEndToEndUnaudited$'
go test -v ./test -run '^TestWindowsRecordedCWDVolumeAmbiguity$'
```

These fixtures establish the shape expected by adapters and confirm that
Windows path handling works with synthetic metadata. They do NOT verify that
real vendor installations (Codex, Claude, Cursor worktree containers on Windows)
match these layouts. Only the agent-state cleanup test exercises actual file
deletion, inside its synthetic profile.

## Unaudited areas

These areas are unsupported or unaudited:

- Native arm64 installation/execution is unaudited; `install.ps1` and manual
  installation are available, but `install.sh` does not update `aibris.exe`.
- The Go build cache is discovered as process `$GOCACHE`, else the `go env -w`
  file, else `%LocalAppData%\go-build`. A configured GOCACHE outside requested
  roots is skipped rather than falling back. Cache candidates and command
  authorization come from the live catalog; execution re-derives the recipe
  and pins its cache environment to the canonical scanned target. Removed or
  changed recipes refuse execution and fallback. This is a mutation boundary,
  not a guarantee that every vendor cache installation is discovered; see
  [SPEC.md](SPEC.md) for command-backed cleanup.
- Real Windows vendor-store layouts and migrations for Codex, Claude, Cursor,
  Windsurf, Gradle, and Cargo have not been broadly audited. Coverage of a
  fixture or a conventional home-relative dot directory is not a promise that
  every installed vendor layout is discovered.
- Registry-based, roaming-AppData, LocalAppData, mapped-drive, network-share,
  junction, and other reparse-point discovery layouts are not advertised as
  supported adapters. Safety checks are expected to fail closed when identity
  or containment cannot be established.
- Xcode cache discovery is intentionally excluded on Windows; it is enabled
  only on macOS.

Always run `aibris.exe scan --json` and `aibris.exe clean --dry-run` and inspect
the reported absolute paths before authorizing cleanup.
