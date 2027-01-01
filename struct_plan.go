package zog

import (
	"cmp"
	"reflect"
	"slices"
	"sync/atomic"

	p "github.com/Oudwins/zog/pkgs/internals"
)

// structPlan holds the work that is the same every time a schema runs against a struct type.
type structPlan struct {
	model  reflect.Type
	tag    string // struct tag that names the input keys, empty if there is none
	fields []plannedField
}

type plannedField struct {
	name   string
	schema ZogSchema
	meta   reflect.StructField
	found  bool   // false if the struct has no such field
	key    string // the plan's tag, the zog tag or the shape key, in that order
}

// structPlans is copied on write, so goroutines sharing a schema can read it without a lock.
type structPlans struct {
	list atomic.Pointer[[]*structPlan]
}

// A schema is normally used with one or two struct types. The limit only stops generated types from growing the cache forever.
const maxStructPlans = 16

func (v *DynamicStructSchema) planFor(model reflect.Type, tag string) *structPlan {
	if v.plans == nil { // Zero value schema, not built with Struct()
		return v.buildPlan(model, tag)
	}
	old := v.plans.list.Load()
	var plans []*structPlan
	if old != nil {
		plans = *old
	}
	for _, plan := range plans {
		if plan.model == model && plan.tag == tag {
			return plan
		}
	}
	plan := v.buildPlan(model, tag)
	next := append([]*structPlan{plan}, plans[:min(len(plans), maxStructPlans-1)]...)
	// Losing the race only means that a later call builds this plan again
	v.plans.list.CompareAndSwap(old, &next)
	return plan
}

func (v *DynamicStructSchema) buildPlan(model reflect.Type, tag string) *structPlan {
	plan := &structPlan{model: model, tag: tag, fields: make([]plannedField, len(v.fields))}
	for i, field := range v.fields {
		f := plannedField{name: field.name, schema: field.schema}
		if field.meta != nil {
			f.meta, f.found = *field.meta, true
		} else {
			f.meta, f.found = model.FieldByName(structFieldName(field.name))
		}
		f.key = p.GetKeyFromField(f.meta, field.name, &tag)
		plan.fields[i] = f
	}
	if v.model == nil {
		// Dynamic shapes have no order of their own, so use the order of the struct. Stable because an
		// extension may target the same field as its base ("name" and "Name") and has to run after it
		slices.SortStableFunc(plan.fields, func(a, b plannedField) int {
			if !a.found && !b.found {
				return cmp.Compare(a.name, b.name)
			}
			return slices.Compare(a.meta.Index, b.meta.Index)
		})
	}
	return plan
}
