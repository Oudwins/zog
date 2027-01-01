package zog

import (
	"slices"

	"github.com/Oudwins/zog/zconst"
)

// Every Clone method returns a separate schema that starts with the same rules, so chaining onto one never changes the other.
// Clones are shallow: child schemas (i.e struct fields or slice elements) are shared with the original.

// cloneMeta copies the metadata in GlobalMetaRegistry to a clone. An id can only belong to one schema, so it is not copied.
func cloneMeta[S ZogSchema](from, to S) S {
	m := GlobalMetaRegistry.Get(from)
	delete(m, zconst.MetaKeyID)
	if len(m) > 0 {
		GlobalMetaRegistry.Add(to, m)
	}
	return to
}

// Clone returns a copy of the schema. Rules added to the copy do not affect the original.
func (v *StringSchema[T]) Clone() *StringSchema[T] {
	c := *v
	c.processors = slices.Clone(v.processors)
	return cloneMeta(v, &c)
}

// Clone returns a copy of the schema. Rules added to the copy do not affect the original.
func (v *NumberSchema[T]) Clone() *NumberSchema[T] {
	c := *v
	c.processors = slices.Clone(v.processors)
	return cloneMeta(v, &c)
}

// Clone returns a copy of the schema. Rules added to the copy do not affect the original.
func (v *BoolSchema[T]) Clone() *BoolSchema[T] {
	c := *v
	c.processors = slices.Clone(v.processors)
	return cloneMeta(v, &c)
}

// Clone returns a copy of the schema. Rules added to the copy do not affect the original.
func (v *TimeSchema) Clone() *TimeSchema {
	c := *v
	c.processors = slices.Clone(v.processors)
	if EXHAUSTIVE_METADATA {
		if format, ok := RegistryGet(exMetaRegistry, v, EX_META_KEY_FORMAT); ok {
			RegistryAdd(exMetaRegistry, &c, EX_META_KEY_FORMAT, format)
		}
	}
	return cloneMeta(v, &c)
}

// Clone returns a copy of the schema. Rules added to the copy do not affect the original.
func (v *AnySchema) Clone() *AnySchema {
	c := *v
	c.processors = slices.Clone(v.processors)
	return cloneMeta(v, &c)
}

// Clone returns a copy of the schema. Rules added to the copy do not affect the original. The element schema is shared.
func (v *SliceSchema[T]) Clone() *SliceSchema[T] {
	c := *v
	c.processors = slices.Clone(v.processors)
	return cloneMeta(v, &c)
}

// Clone returns a copy of the schema. Rules added to the copy do not affect the original. The key and value schemas are shared.
func (v *MapSchema[K, V]) Clone() *MapSchema[K, V] {
	c := *v
	c.processors = slices.Clone(v.processors)
	return cloneMeta(v, &c)
}

// Clone returns a copy of the schema. Rules added to the copy do not affect the original. The field schemas are shared.
// The copy has the fields the Shape has now. Later changes to the Shape map only affect the original.
func (v *DynamicStructSchema) Clone() *DynamicStructSchema {
	return cloneMeta(v, v.cloneShallow())
}

// Clone returns a copy of the schema. Rules added to the copy do not affect the original. The field schemas are shared.
func (s *StructSchema[T]) Clone() *StructSchema[T] {
	return cloneMeta(s, &StructSchema[T]{*s.cloneShallow()})
}

// Clone returns a copy of the schema. Rules added to the copy do not affect the original. The inner schema is shared.
func (v *PointerSchema[T]) Clone() *PointerSchema[T] {
	c := *v
	return cloneMeta(v, &c)
}

// Clone returns a copy of the schema with its own metadata. The inner schema is shared.
func (s *PreprocessSchema[F, T]) Clone() *PreprocessSchema[F, T] {
	c := *s
	return cloneMeta(s, &c)
}

// Clone returns a copy of the schema with its own metadata. The inner schema is shared.
func (s *BoxedSchema[B, T]) Clone() *BoxedSchema[B, T] {
	c := *s
	return cloneMeta(s, &c)
}

// Clone returns a copy of the schema with its own metadata.
func (c *Custom[T]) Clone() *Custom[T] {
	out := *c
	return cloneMeta(c, &out)
}

// Clone returns a copy of the schema with its own metadata. The schema passed to Use is shared.
func (c *CustomSchema) Clone() *CustomSchema {
	out := *c
	return cloneMeta(c, &out)
}

// Clone returns a copy of the schema with its own metadata. The branch schemas are shared.
func (u *DynamicUnionSchema) Clone() *DynamicUnionSchema {
	return cloneMeta(u, &DynamicUnionSchema{schemas: slices.Clone(u.schemas)})
}

// Clone returns a copy of the schema with its own metadata. The branch schemas are shared.
func (u *UnionSchema[T]) Clone() *UnionSchema[T] {
	return cloneMeta(u, &UnionSchema[T]{unionBase{schemas: slices.Clone(u.schemas)}})
}

// Clone returns a copy of the reference with its own metadata. Both refer to the same recursive schema.
func (l *lazySchema) Clone() *lazySchema {
	return cloneMeta(l, &lazySchema{fn: l.get, edited: l.edited})
}

// Clone returns a copy of the reference with its own metadata. Both refer to the same recursive schema.
func (l *LazySchema[T]) Clone() *LazySchema[T] {
	return cloneMeta(l, &LazySchema[T]{l.lazySchema})
}
