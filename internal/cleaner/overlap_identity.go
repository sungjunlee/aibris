package cleaner

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"unicode/utf8"
)

type canonicalPathIdentity struct {
	raw       string
	canonical string
	info      os.FileInfo
}

func canonicalExistingPathIdentity(path string) (canonicalPathIdentity, error) {
	raw := strings.TrimSpace(path)
	if raw == "" || !filepath.IsAbs(raw) {
		return canonicalPathIdentity{}, fmt.Errorf("path is not absolute")
	}
	raw = filepath.Clean(raw)
	canonical, err := filepath.EvalSymlinks(raw)
	if err != nil {
		return canonicalPathIdentity{}, fmt.Errorf("resolving %q: %w", raw, err)
	}
	canonical = filepath.Clean(canonical)
	info, err := os.Stat(canonical)
	if err != nil {
		return canonicalPathIdentity{}, fmt.Errorf("reading %q: %w", canonical, err)
	}
	return canonicalPathIdentity{raw: raw, canonical: canonical, info: info}, nil
}

func (identity canonicalPathIdentity) unchanged() error {
	current, err := canonicalExistingPathIdentity(identity.raw)
	if err != nil {
		return err
	}
	return identity.matches(current)
}

func (identity canonicalPathIdentity) matches(current canonicalPathIdentity) error {
	if !pathsEqualForIdentity(identity.canonical, current.canonical) {
		return fmt.Errorf("canonical path changed from %q to %q", identity.canonical, current.canonical)
	}
	if identity.info == nil || current.info == nil || !os.SameFile(identity.info, current.info) {
		return fmt.Errorf("filesystem identity changed at %q", identity.canonical)
	}
	return nil
}

// pathsEqualForIdentity is the spelling check. Existing objects must also
// pass SameFile, including on case-sensitive macOS and Windows volumes.
func pathsEqualForIdentity(a, b string) bool {
	return overlapSpellingsEqual(a, b, runtime.GOOS)
}

func overlapSpellingsEqual(a, b, platform string) bool {
	if a == b {
		return true
	}
	if platform != "darwin" && platform != "windows" {
		return false
	}
	if !utf8.ValidString(a) || !utf8.ValidString(b) {
		return false
	}
	return strings.EqualFold(canonicalDecomposition(a), canonicalDecomposition(b))
}

// Keep stat results local to a comparison or plan. Revalidation must never
// reuse filesystem evidence from a previous plan.
type overlapStats struct {
	files map[string]os.FileInfo
	err   error
}

func newOverlapStats() *overlapStats {
	return &overlapStats{files: make(map[string]os.FileInfo)}
}

func (s *overlapStats) stat(path string) os.FileInfo {
	if info, ok := s.files[path]; ok {
		return info
	}
	info, err := os.Stat(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) && s.err == nil {
		s.err = err
	}
	s.files[path] = info
	return info
}

func (s *overlapStats) equal(a, b string) bool {
	if a == b {
		return true
	}
	if filepath.IsAbs(a) && filepath.IsAbs(b) {
		left, right := s.stat(a), s.stat(b)
		if left != nil && right != nil {
			return os.SameFile(left, right)
		}
	}
	return pathsEqualForIdentity(a, b)
}

// Compare only the prospective owner to each ancestor. A shared ancestor
// of two siblings is not evidence of containment.
func (s *overlapStats) contains(parent, child string) bool {
	for {
		next := filepath.Dir(child)
		if next == child || child == ".." {
			return false
		}
		if s.equal(parent, next) {
			return true
		}
		child = next
	}
}

// PathContains reports strict containment, excluding aliases of the parent.
func PathContains(parent, child string) bool {
	return newOverlapStats().strictlyContains(filepath.Clean(parent), filepath.Clean(child))
}

func (s *overlapStats) strictlyContains(parent, child string) bool {
	return !s.equal(parent, child) && s.contains(parent, child)
}

func canonicalOverlapRelation(target, agentState string) (OverlapSafetyRelation, bool) {
	stats := newOverlapStats()
	return stats.relation(filepath.Clean(target), filepath.Clean(agentState))
}

func (s *overlapStats) relation(target, agentState string) (OverlapSafetyRelation, bool) {
	if s.equal(target, agentState) {
		return OverlapRelationExact, true
	}
	if s.contains(agentState, target) {
		return OverlapRelationAgentStateAncestor, true
	}
	if s.contains(target, agentState) {
		return OverlapRelationAgentStateDescendant, true
	}
	return "", false
}

func ambiguousAgentStateMayOverlap(
	target canonicalPathIdentity,
	agentStatePath string,
) (bool, error) {
	rawAgentState := filepath.Clean(strings.TrimSpace(agentStatePath))
	if !filepath.IsAbs(rawAgentState) {
		return false, nil
	}

	stats := newOverlapStats()
	for _, targetPath := range []string{target.raw, target.canonical} {
		if _, overlaps := stats.relation(targetPath, rawAgentState); overlaps {
			return true, nil
		}
	}

	resolved, err := resolvePathWithUnresolvedSuffix(rawAgentState, 0)
	if err != nil {
		return false, fmt.Errorf("resolving %q: %w", rawAgentState, err)
	}
	if resolved == rawAgentState {
		return false, stats.err
	}
	for _, targetPath := range []string{target.raw, target.canonical} {
		if _, overlaps := stats.relation(targetPath, resolved); overlaps {
			return true, nil
		}
	}
	return false, stats.err
}

func resolvePathWithUnresolvedSuffix(path string, symlinkDepth int) (string, error) {
	if symlinkDepth > 255 {
		return "", fmt.Errorf("too many symlinks resolving %q", path)
	}

	current := filepath.Clean(path)
	var suffix []string
	for {
		info, err := os.Lstat(current)
		if err == nil {
			if info.Mode()&os.ModeSymlink != 0 {
				linkTarget, err := os.Readlink(current)
				if err != nil {
					return "", err
				}
				if !filepath.IsAbs(linkTarget) {
					linkTarget = filepath.Join(filepath.Dir(current), linkTarget)
				}
				current, err = resolvePathWithUnresolvedSuffix(linkTarget, symlinkDepth+1)
				if err != nil {
					return "", err
				}
			} else {
				current, err = filepath.EvalSymlinks(current)
				if err != nil {
					return "", err
				}
			}
			for _, part := range suffix {
				current = filepath.Join(current, part)
			}
			return filepath.Clean(current), nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return "", err
		}

		parent := filepath.Dir(current)
		if parent == current {
			return "", err
		}
		suffix = append([]string{filepath.Base(current)}, suffix...)
		current = parent
	}
}
