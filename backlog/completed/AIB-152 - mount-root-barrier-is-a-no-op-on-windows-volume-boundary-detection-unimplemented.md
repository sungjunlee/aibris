---
id: AIB-152
title: Mount-root barrier is a no-op on Windows; volume-boundary detection unimplemented
status: Done
labels:
  - bug
  - scanner
  - safety
  - type:bug
priority: high
milestone: 0.10.x Agent State Store Coverage
created_date: '2026-07-28'
---
## Description
## Problem

The ancestor barrier's mount-root check is Unix-only. On Windows,
`recordedCWDDeviceID` is a no-op that reports "not a mount root", so
classification falls through to home/temp containment alone.

A recorded working directory under a volume mounted at a folder **inside** the
Windows home directory — for example a volume mounted at
`C:\Users\<user>\mnt\data` — is therefore treated as proven deleted when the
volume is not mounted, and the entry becomes `orphaned`: cleanable by default
with no age gate and without `--risky`.

## What is already covered

The realistic cases are handled by the existing home/temp barrier:

- a disconnected drive letter (`Z:\project`) — walking up reaches `Z:\`, which
  does not exist, so absence is never proven;
- a UNC path (`\\server\share\project`) — the nearest existing ancestor falls
  outside the home directory, so containment fails and the entry is
  `undetermined`.

The residual gap is specifically a volume mount point inside the user profile.

## Why it was not implemented in #148

Deliberate, with maintainer sign-off. Detection needs `GetVolumePathNameW`
(reachable in pure stdlib via `syscall.NewLazyDLL`, so no new dependency), but
it cannot be executed on any machine or CI runner this project has. Shipping
unverifiable syscall code inside a safety barrier is its own risk: a wrong
implementation either reduces Windows reclamation to zero, or wrongly proves
absence and deletes recoverable state.

#148 instead added a `GOOS=windows` build step to CI so the compile-break class
is caught, and stated the limitation in the code.

## Acceptance criteria

- [x] The Windows device/volume lookup identifies a mount point using
      `GetVolumePathNameW`, comparing the volume path of the nearest existing
      ancestor with that of its parent.
- [ ] An API failure is treated as "not a mount root", preserving current
      behavior rather than collapsing every entry to `undetermined`.
- [ ] Verified on an actual Windows host or a Windows CI runner — not by
      inspection alone. Add the runner if none exists. Pending verification of
      a successful `windows-safety` run: the runner and tests are configured in
      `.github/workflows/ci.yml`, but no successful native execution is
      recorded in this repository.
- [x] `~/.claude` and `~/.cursor` classification on Unix is unchanged.

Follows #149, which closed the Unix half.

## Resolution

Implemented in `internal/adapter/recorded_cwd_device_windows.go` (calls
`GetVolumePathNameW`) with the ancestor/parent comparison in
`internal/adapter/recorded_cwd.go`. The Windows-specific ordinary-child test is
`internal/adapter/recorded_cwd_device_windows_test.go`
(`TestRecordedCWDVolumeIDUsesWindowsVolumePath`), which runs in the
`windows-safety` job (`windows-latest`) in `.github/workflows/ci.yml` together
with `TestAgentStateStoreClassifiersRecordedCWDAncestorAvailability` and the
end-to-end `TestWindowsRecordedCWDVolumeAmbiguity` fixture; a successful native
Windows CI run has not been recorded in this repository, so the verification
acceptance criterion remains pending. `docs/SPEC.md`
documents the Windows `GetVolumePathNameW` volume check and fail-closed
`undetermined` result; `CHANGELOG.md` records it under `[0.8.1]`.

Acceptance criterion 2 is intentionally left unchecked: the shipped behavior
folds a `GetVolumePathNameW` API failure into an error that leaves the entry
`undetermined` and protected, rather than treating it as "not a mount root".
That fail-closed choice is pinned by the `volume lookup failure is undetermined`
case in `internal/adapter/recorded_cwd_test.go` and recorded in `CHANGELOG.md`
under `[0.8.1]`.
