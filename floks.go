package floksgo

import (
	"fmt"

	frnlgo "github.com/dinilmusick/FrnlGO"
)

// Renderer renders a UI component given props and FrnlGO state.
type Renderer func(props map[string]any, store *frnlgo.StateStore) string

// ComponentRegistry manages reusable UI components bound to FrnlGO.
type ComponentRegistry struct {
	Store      *frnlgo.StateStore
	components map[string]Renderer
}

// NewComponentRegistry creates a ComponentRegistry.
func NewComponentRegistry(store *frnlgo.StateStore) *ComponentRegistry {
	if store == nil {
		store = frnlgo.NewStateStore()
	}
	return &ComponentRegistry{
		Store:      store,
		components: make(map[string]Renderer),
	}
}

// Register binds a named component renderer.
func (r *ComponentRegistry) Register(name string, fn Renderer) {
	r.components[name] = fn
}

// Render renders a registered component.
func (r *ComponentRegistry) Render(name string, props map[string]any) (string, error) {
	fn, ok := r.components[name]
	if !ok {
		return "", fmt.Errorf("component %q not registered", name)
	}
	return fn(props, r.Store), nil
}
