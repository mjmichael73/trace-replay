package importer

import (
	"fmt"
	"sync"
)

// Registry holds registered importers by name.
type Registry struct {
	mu       sync.RWMutex
	importers map[string]Importer
}

// NewRegistry creates an empty importer registry.
func NewRegistry() *Registry {
	return &Registry{
		importers: make(map[string]Importer),
	}
}

// Register adds an importer to the registry.
func (r *Registry) Register(i Importer) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	name := i.Name()
	if _, exists := r.importers[name]; exists {
		return fmt.Errorf("importer %q already registered", name)
	}
	r.importers[name] = i
	return nil
}

// Get returns an importer by name.
func (r *Registry) Get(name string) (Importer, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	i, ok := r.importers[name]
	if !ok {
		return nil, fmt.Errorf("importer %q not found", name)
	}
	return i, nil
}

// Names returns all registered importer names.
func (r *Registry) Names() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	names := make([]string, 0, len(r.importers))
	for name := range r.importers {
		names = append(names, name)
	}
	return names
}

// DefaultRegistry contains all built-in importers.
func DefaultRegistry() *Registry {
	r := NewRegistry()
	_ = r.Register(NewNDJSON())
	_ = r.Register(NewHAR())
	_ = r.Register(NewNginx())
	return r
}
