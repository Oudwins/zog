package zog

import "slices"

// Merge combines schemas. Later fields override earlier ones and the last
// schema supplies Strict. Nested schemas are shared.
func (v *DynamicStructSchema) Merge(other *DynamicStructSchema, others ...*DynamicStructSchema) *DynamicStructSchema {
	out := v.cloneShallow()
	merge := func(s *DynamicStructSchema) {
		out.addFields(s)
		out.processors = append(out.processors, s.processors...)
		out.strict = s.strict
	}
	merge(other)
	for _, s := range others {
		merge(s)
	}
	return out
}

func (v *DynamicStructSchema) cloneShallow() *DynamicStructSchema {
	out := *v
	out.shape = nil
	out.fields = v.copyFields()
	out.processors = slices.Clone(v.processors)
	return &out
}

func (v *DynamicStructSchema) copyFields() []structField {
	return slices.AppendSeq(make([]structField, 0, len(v.shape)+len(v.fields)), v.allFields)
}

func (v *DynamicStructSchema) addFields(other *DynamicStructSchema) {
	for f := range other.allFields {
		i := slices.IndexFunc(v.fields, func(existing structField) bool { return existing.name == f.name })
		if i < 0 {
			v.fields = append(v.fields, f)
		} else {
			v.fields[i] = f
		}
	}
}

// Omit makes a shallow copy without the specified keys.
func (v *DynamicStructSchema) Omit(keys ...any) *DynamicStructSchema {
	return v.selectFields(false, keys)
}

// Pick makes a shallow copy containing only the specified keys.
func (v *DynamicStructSchema) Pick(keys ...any) *DynamicStructSchema {
	return v.selectFields(true, keys)
}

func (v *DynamicStructSchema) selectFields(pick bool, keys []any) *DynamicStructSchema {
	selected := make(map[string]bool, len(keys))
	for _, key := range keys {
		switch k := key.(type) {
		case string:
			selected[k] = true
		case map[string]bool:
			for name, keep := range k {
				if keep {
					selected[name] = true
				}
			}
		}
	}

	out := v.cloneShallow()
	out.fields = slices.DeleteFunc(out.fields, func(f structField) bool {
		match := selected[f.name]
		delete(selected, f.name)
		return match != pick
	})
	if pick && v.model == nil {
		// Dynamic Pick retains unknown keys for field resolution at execution.
		for name := range selected {
			out.fields = append(out.fields, structField{name: name})
		}
	}
	return out
}

// Extend makes a shallow copy with additional or replacement fields.
func (v *DynamicStructSchema) Extend(shape Shape) *DynamicStructSchema {
	out := v.cloneShallow()
	out.addFields(Struct(shape))
	return out
}
