package zog

import "slices"

// Merge combines schemas. Later fields override earlier ones and the last
// schema supplies Strict. Nested schemas are shared.
func (v *StructMapSchema) Merge(other *StructMapSchema, others ...*StructMapSchema) *StructMapSchema {
	out := v.cloneShallow()
	merge := func(s *StructMapSchema) {
		out.addFields(s.fields)
		out.processors = append(out.processors, s.processors...)
		out.strict = s.strict
	}
	merge(other)
	for _, s := range others {
		merge(s)
	}
	return out
}

func (v *StructMapSchema) cloneShallow() *StructMapSchema {
	out := *v
	out.fields = slices.Clone(v.fields)
	out.processors = slices.Clone(v.processors)
	return &out
}

func (v *StructMapSchema) addFields(fields []structField) {
	for _, f := range fields {
		i := slices.IndexFunc(v.fields, func(existing structField) bool { return existing.name == f.name })
		if i < 0 {
			v.fields = append(v.fields, f)
		} else {
			v.fields[i] = f
		}
	}
}

// Omit makes a shallow copy without the specified keys.
func (v *StructMapSchema) Omit(keys ...any) *StructMapSchema {
	return v.selectFields(false, keys)
}

// Pick makes a shallow copy containing only the specified keys.
func (v *StructMapSchema) Pick(keys ...any) *StructMapSchema {
	return v.selectFields(true, keys)
}

func (v *StructMapSchema) selectFields(pick bool, keys []any) *StructMapSchema {
	out := v.cloneShallow()
	out.fields = slices.DeleteFunc(out.fields, func(f structField) bool {
		for _, key := range keys {
			switch k := key.(type) {
			case string:
				if k == f.name {
					return !pick
				}
			case map[string]bool:
				if k[f.name] {
					return !pick
				}
			}
		}
		return pick
	})
	return out
}

// Extend makes a shallow copy with additional or replacement fields.
func (v *StructMapSchema) Extend(shape Shape) *StructMapSchema {
	out := v.cloneShallow()
	out.addFields(Struct(shape).fields)
	return out
}
