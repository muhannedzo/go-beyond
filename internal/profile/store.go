package profile

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// Store persists a single Profile as a JSON file on disk.
// It is safe for concurrent use.
type Store struct {
	mu      sync.RWMutex
	path    string
	profile Profile
}

// NewStore loads the profile at path, starting from an empty profile when the
// file does not exist yet.
func NewStore(path string) (*Store, error) {
	s := &Store{path: path}

	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) || (err == nil && len(data) == 0) {
		return s, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read profile %q: %w", path, err)
	}
	if err := json.Unmarshal(data, &s.profile); err != nil {
		return nil, fmt.Errorf("parse profile %q: %w", path, err)
	}
	return s, nil
}

// Get returns a deep copy of the current profile.
func (s *Store) Get() Profile {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.profile.clone()
}

// Save replaces the profile and writes it to disk.
func (s *Store) Save(p Profile) (Profile, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.profile = p.clone()
	if err := s.write(); err != nil {
		return Profile{}, err
	}
	return s.profile.clone(), nil
}

// Update mutates the current profile under a write lock and persists it.
func (s *Store) Update(fn func(*Profile)) (Profile, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	fn(&s.profile)
	if err := s.write(); err != nil {
		return Profile{}, err
	}
	return s.profile.clone(), nil
}

// write persists the profile atomically: a temp file is written first and then
// renamed over the target, so a crash can never leave a half-written profile.
func (s *Store) write() error {
	if dir := filepath.Dir(s.path); dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("create profile dir: %w", err)
		}
	}
	data, err := json.MarshalIndent(s.profile, "", "  ")
	if err != nil {
		return fmt.Errorf("encode profile: %w", err)
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return fmt.Errorf("write profile: %w", err)
	}
	if err := os.Rename(tmp, s.path); err != nil {
		return fmt.Errorf("commit profile: %w", err)
	}
	return nil
}

// clone returns a deep copy so callers can never mutate stored state by aliasing.
func (p Profile) clone() Profile {
	c := p
	c.Skills = append([]SkillLevel(nil), p.Skills...)
	c.Goal.TargetSkills = append([]int(nil), p.Goal.TargetSkills...)
	c.GapOverrides.Added = append([]int(nil), p.GapOverrides.Added...)
	c.GapOverrides.Removed = append([]int(nil), p.GapOverrides.Removed...)
	c.Completed = append([]int(nil), p.Completed...)
	return c
}
