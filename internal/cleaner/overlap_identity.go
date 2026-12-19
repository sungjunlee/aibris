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
	left, right := overlapPath{path: a}, overlapPath{path: b}
	return left.sameSpelling(&right, platform)
}

// PathComparisons caches path resolution and identity for one planning or
// reporting pass. Compare cleaned paths (such as TargetPathKey results).
// Never reuse it across revalidation or mutation boundaries.
type PathComparisons struct {
	keys            map[string]string
	representatives []*overlapPath
	paths           map[string]*overlapPath
	err             error
}

type overlapPath struct {
	path     string
	info     os.FileInfo
	parent   *overlapPath
	foldable string
	group    string
}

func NewPathComparisons() *PathComparisons {
	return &PathComparisons{paths: make(map[string]*overlapPath)}
}

func (s *PathComparisons) TargetPathKey(raw string) (string, bool) {
	if key, ok := s.keys[raw]; ok {
		return key, key != ""
	}
	if s.keys == nil {
		s.keys = make(map[string]string)
	}
	key, ok := TargetPathKey(raw)
	s.keys[raw] = key
	return key, ok
}

// groupKey assigns one canonical spelling to all aliases in a target set.
// Keep this separate from TargetPathKey so raw mutation paths stay intact.
func (s *PathComparisons) groupKey(path string) string {
	p := s.lookup(path)
	if p.group != "" {
		return p.group
	}
	for _, existing := range s.representatives {
		if s.sameTarget(existing, p) {
			p.group = existing.path
			return p.group
		}
	}
	p.group = path
	s.representatives = append(s.representatives, p)
	return path
}

// Hard links overlap for safety, but removing one entry leaves the other.
func (s *PathComparisons) sameTarget(a, b *overlapPath) bool {
	if a == b || a.path == b.path {
		return true
	}
	if !a.equal(b) {
		return false
	}
	if a.info == nil || b.info == nil || a.info.IsDir() {
		return true
	}
	dir := filepath.Dir(a.path)
	if !a.sameSpelling(b, runtime.GOOS) || !s.Equal(dir, filepath.Dir(b.path)) {
		return false
	}
	left, right := filepath.Base(a.path), filepath.Base(b.path)
	if left == right {
		return true
	}
	// Even fold-equivalent names can be separate links on a case-sensitive volume.
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	var foundLeft, foundRight bool
	for _, entry := range entries {
		foundLeft = foundLeft || entry.Name() == left
		foundRight = foundRight || entry.Name() == right
	}
	return !foundLeft || !foundRight
}

func (s *PathComparisons) seed(identity canonicalPathIdentity) {
	s.paths[identity.canonical] = &overlapPath{path: identity.canonical, info: identity.info}
}

func (s *PathComparisons) lookup(path string) *overlapPath {
	if p := s.paths[path]; p != nil {
		return p
	}
	p := &overlapPath{path: path}
	if filepath.IsAbs(path) {
		info, err := os.Stat(path)
		if err != nil && !errors.Is(err, os.ErrNotExist) && s.err == nil {
			s.err = err
		}
		p.info = info
	}
	s.paths[path] = p
	return p
}

func (p *overlapPath) spelling() string {
	if p.foldable == "" && utf8.ValidString(p.path) {
		p.foldable = canonicalDecomposition(p.path)
	}
	return p.foldable
}

func (p *overlapPath) equal(other *overlapPath) bool {
	if p == other || p.path == other.path {
		return true
	}
	if p.info != nil && other.info != nil {
		return os.SameFile(p.info, other.info)
	}
	return p.sameSpelling(other, runtime.GOOS)
}

func (p *overlapPath) sameSpelling(other *overlapPath, platform string) bool {
	if platform != "darwin" && platform != "windows" {
		return false
	}
	left := p.spelling()
	return left != "" && strings.EqualFold(left, other.spelling())
}

// Cache the ancestor walk as well as the stats. An alias can have a
// different depth, so stopping at the owner's lexical depth is unsafe.
func (s *PathComparisons) contains(parent, child *overlapPath) bool {
	for {
		if child.parent == nil {
			next := filepath.Dir(child.path)
			if next == child.path || child.path == ".." {
				return false
			}
			child.parent = s.lookup(next)
		}
		child = child.parent
		if parent.equal(child) {
			return true
		}
	}
}

func (s *PathComparisons) Equal(a, b string) bool {
	return a == b || s.lookup(a).equal(s.lookup(b))
}

// EqualOrContains includes exact aliases of the owner.
func (s *PathComparisons) EqualOrContains(parent, child string) bool {
	if parent == child {
		return true
	}
	a, b := s.lookup(parent), s.lookup(child)
	return a.equal(b) || s.contains(a, b)
}

// PathContains reports strict containment, excluding aliases of the parent.
func PathContains(parent, child string) bool {
	return NewPathComparisons().StrictlyContains(filepath.Clean(parent), filepath.Clean(child))
}

func (s *PathComparisons) StrictlyContains(parent, child string) bool {
	if parent == child {
		return false
	}
	a, b := s.lookup(parent), s.lookup(child)
	return !a.equal(b) && s.contains(a, b)
}

func canonicalOverlapRelation(target, agentState string) (OverlapSafetyRelation, bool) {
	return NewPathComparisons().relation(filepath.Clean(target), filepath.Clean(agentState))
}

func (s *PathComparisons) relation(target, agentState string) (OverlapSafetyRelation, bool) {
	if target == agentState {
		return OverlapRelationExact, true
	}
	a, b := s.lookup(target), s.lookup(agentState)
	if a.equal(b) {
		return OverlapRelationExact, true
	}
	if s.contains(b, a) {
		return OverlapRelationAgentStateAncestor, true
	}
	if s.contains(a, b) {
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

	stats := NewPathComparisons()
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
