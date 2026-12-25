package zog

//go:generate go run ./cmd/gen/internal/metadata

import (
	"maps"
	"sync"

	p "github.com/Oudwins/zog/pkgs/internals"
	"github.com/Oudwins/zog/pkgs/internals/weakmap"
	"github.com/Oudwins/zog/zconst"
)

// ZogMetaRegistry stores metadata for schemas. Writes cannot fail so the fluent metadata methods can be chained.
type ZogMetaRegistry interface {
	// Add merges m into the metadata stored for s.
	Add(s ZogSchema, m SchemaMetadata)
	// Get returns a copy of the metadata stored for s, or nil if there is none.
	Get(s ZogSchema) SchemaMetadata
	Has(s ZogSchema) bool
	Remove(s ZogSchema)
	Clear()
	// GetByID returns the schema registered with the given zconst.MetaKeyID, or nil if there is none.
	GetByID(id string) ZogSchema
}

type SchemaMetadata = map[string]any

var GlobalMetaRegistry ZogMetaRegistry = NewMetaRegistry()

var _ ZogMetaRegistry = &DefaultZogMetaRegistry{}

func NewMetaRegistry() ZogMetaRegistry {
	return &DefaultZogMetaRegistry{}
}

// DefaultZogMetaRegistry is safe for concurrent use. It does not keep schemas alive, unless they are registered with an id
// or referenced from metadata values in the same registry.
type DefaultZogMetaRegistry struct {
	m   weakmap.Map[SchemaMetadata]
	ids map[string]ZogSchema
	mux sync.RWMutex
}

// metaRefFor panics unless s is one of zog's schema types. A type that embeds a schema inherits its metaRef,
// so the pointer check rejects it instead of letting it share the embedded schema's entry.
func metaRefFor(s ZogSchema) weakmap.Ref {
	ref := s.metaRef()
	if ref.Pointer() != any(s) {
		p.Panicf(p.PanicMetaUnsupportedSchema, s)
	}
	return ref
}

func (r *DefaultZogMetaRegistry) Add(s ZogSchema, m SchemaMetadata) {
	ref := metaRefFor(s)
	r.mux.Lock()
	defer r.mux.Unlock()

	id, hasID := m[zconst.MetaKeyID]
	idStr, isString := id.(string)
	if hasID && !isString {
		p.Panicf(p.PanicMetaIDType, id)
	}
	if other, ok := r.ids[idStr]; hasID && ok && other != s {
		p.Panicf(p.PanicMetaDuplicateID, idStr)
	}

	current, ok := r.m.Get(ref)
	if !ok {
		current = SchemaMetadata{}
		r.m.Set(ref, current)
	}
	if hasID {
		if old, ok := current[zconst.MetaKeyID].(string); ok {
			delete(r.ids, old)
		}
		if r.ids == nil {
			r.ids = map[string]ZogSchema{}
		}
		r.ids[idStr] = s
	}
	maps.Copy(current, m)
}

func (r *DefaultZogMetaRegistry) Get(s ZogSchema) SchemaMetadata {
	ref := metaRefFor(s)
	r.mux.RLock()
	defer r.mux.RUnlock()
	metadata, _ := r.m.Get(ref)
	return maps.Clone(metadata)
}

func (r *DefaultZogMetaRegistry) Has(s ZogSchema) bool {
	_, ok := r.m.Get(metaRefFor(s))
	return ok
}

func (r *DefaultZogMetaRegistry) Remove(s ZogSchema) {
	ref := metaRefFor(s)
	r.mux.Lock()
	defer r.mux.Unlock()
	metadata, _ := r.m.Get(ref)
	if id, ok := metadata[zconst.MetaKeyID].(string); ok {
		delete(r.ids, id)
	}
	r.m.Delete(ref)
}

func (r *DefaultZogMetaRegistry) Clear() {
	r.mux.Lock()
	defer r.mux.Unlock()
	r.m.Clear()
	r.ids = nil
}

func (r *DefaultZogMetaRegistry) GetByID(id string) ZogSchema {
	r.mux.RLock()
	defer r.mux.RUnlock()
	return r.ids[id]
}
