package zog

//go:generate go run ./cmd/gen/metadata

import (
	"maps"
	"runtime"
	"sync"

	p "github.com/Oudwins/zog/pkgs/internals"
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
	m        map[any]SchemaMetadata
	cleanups map[any]runtime.Cleanup
	ids      map[string]ZogSchema
	mux      sync.RWMutex
	self     *metaRegistryHandle
}

// metaRegistryHandle is a heap allocated pointer back to its registry. Cleanups hold it weakly, because Go 1.24 cannot make weak pointers to registries stored in package level variables.
type metaRegistryHandle struct {
	r *DefaultZogMetaRegistry
}

// schemaMetaRef is how a registry identifies a schema. key is a weak pointer and onCollect runs a cleanup once the schema is garbage collected.
type schemaMetaRef struct {
	key       any
	owner     any
	onCollect func(cleanup func(key any)) runtime.Cleanup
}

// metaRefFor panics unless s is one of zog's schema types. A type that embeds a schema inherits its metaRef,
// so the owner check rejects it instead of letting it share the embedded schema's entry.
func metaRefFor(s ZogSchema) schemaMetaRef {
	if r, ok := s.(interface{ metaRef() schemaMetaRef }); ok {
		if ref := r.metaRef(); ref.owner == any(s) {
			return ref
		}
	}
	p.Panicf(p.PanicMetaUnsupportedSchema, s)
	return schemaMetaRef{}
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

	if r.m == nil {
		r.m = map[any]SchemaMetadata{}
	}
	current, ok := r.m[ref.key]
	if !ok {
		current = SchemaMetadata{}
		r.m[ref.key] = current
		if r.cleanups == nil {
			r.cleanups = map[any]runtime.Cleanup{}
		}
		r.cleanups[ref.key] = ref.onCollect(r.collector())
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

func (r *DefaultZogMetaRegistry) collect(key any) {
	r.mux.Lock()
	defer r.mux.Unlock()
	delete(r.m, key)
	delete(r.cleanups, key)
}

func (r *DefaultZogMetaRegistry) Get(s ZogSchema) SchemaMetadata {
	key := metaRefFor(s).key
	r.mux.RLock()
	defer r.mux.RUnlock()
	defer runtime.KeepAlive(s)
	return maps.Clone(r.m[key])
}

func (r *DefaultZogMetaRegistry) Has(s ZogSchema) bool {
	key := metaRefFor(s).key
	r.mux.RLock()
	defer r.mux.RUnlock()
	defer runtime.KeepAlive(s)
	_, ok := r.m[key]
	return ok
}

func (r *DefaultZogMetaRegistry) Remove(s ZogSchema) {
	key := metaRefFor(s).key
	r.mux.Lock()
	defer r.mux.Unlock()
	if id, ok := r.m[key][zconst.MetaKeyID].(string); ok {
		delete(r.ids, id)
	}
	delete(r.m, key)
	r.cleanups[key].Stop()
	delete(r.cleanups, key)
}

func (r *DefaultZogMetaRegistry) Clear() {
	r.mux.Lock()
	defer r.mux.Unlock()
	for _, cleanup := range r.cleanups {
		cleanup.Stop()
	}
	r.m = nil
	r.cleanups = nil
	r.ids = nil
}

func (r *DefaultZogMetaRegistry) GetByID(id string) ZogSchema {
	r.mux.RLock()
	defer r.mux.RUnlock()
	return r.ids[id]
}
