package core

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Migrator struct {
	dir     string
	applied map[string]bool
}

func NewMigrator(dir string) *Migrator {
	return &Migrator{dir: dir, applied: map[string]bool{}}
}

func (m *Migrator) Pending() ([]string, error) {
	entries, err := os.ReadDir(m.dir)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") && !m.applied[e.Name()] {
			out = append(out, e.Name())
		}
	}
	sort.Strings(out)
	return out, nil
}

func (m *Migrator) Migrate(execFn func(name, sql string) error) ([]string, error) {
	pending, err := m.Pending()
	if err != nil {
		return nil, err
	}
	var ran []string
	for _, name := range pending {
		raw, err := os.ReadFile(filepath.Join(m.dir, name))
		if err != nil {
			return ran, err
		}
		if execFn != nil {
			if err := execFn(name, string(raw)); err != nil {
				return ran, err
			}
		}
		m.applied[name] = true
		ran = append(ran, name)
	}
	return ran, nil
}
