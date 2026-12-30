package zog

import (
	"fmt"
	"reflect"

	"github.com/Oudwins/zog/conf"
	p "github.com/Oudwins/zog/pkgs/internals"
	"github.com/Oudwins/zog/pkgs/internals/weakmap"
	"github.com/Oudwins/zog/zconst"
)

var _ ComplexZogSchema = &DynamicStructSchema{}

// DynamicStructSchema resolves fields from a Shape against the destination at runtime.
type DynamicStructSchema struct {
	shape      Shape
	fields     []structField
	model      reflect.Type
	processors []p.ZProcessor[any]
	// defaultVal     any
	required *p.Test[any]
	strict   *p.Test[any]
	// catch          any
}

// Returns the type of the schema
func (v *DynamicStructSchema) getType() zconst.ZogType {
	return zconst.TypeStruct
}

// Sets the coercer for the schema
func (v *DynamicStructSchema) setCoercer(c conf.CoercerFunc) {
	// noop
}

func (v *DynamicStructSchema) metaRef() weakmap.Ref {
	return weakmap.NewRef(v)
}

// ! USER FACING FUNCTIONS

// A map of field names to zog schemas
type Shape map[string]ZogSchema

// Deprecated: use z.Struct(z.Shape{}) instead
// A map of field names to zog schemas
type Schema = Shape

type structField struct {
	name   string
	schema ZogSchema
	meta   *reflect.StructField
}

// Dynamic schemas read the caller's map. Typed and derived schemas own their fields.
func (v *DynamicStructSchema) allFields(yield func(structField) bool) {
	for name, schema := range v.shape {
		if !yield(structField{name: name, schema: schema}) {
			return
		}
	}
	for _, field := range v.fields {
		if !yield(field) {
			return
		}
	}
}

func (f *structField) resolve(model reflect.Type) (reflect.StructField, bool) {
	if f.meta != nil {
		return *f.meta, true
	}
	return model.FieldByName(structFieldName(f.name))
}

// Parses val into destPtr and validates each field based on the schema. Only supports val = map[string]any & dest = &struct
func (v *DynamicStructSchema) Parse(data any, destPtr any, options ...ExecOption) ZogIssueList {
	errs := p.NewErrsList()
	defer errs.Free()
	ctx := p.NewExecCtx(errs, conf.IssueFormatter)
	defer ctx.Free()
	for _, opt := range options {
		opt(ctx)
	}
	path := p.NewPathBuilder()
	defer path.Free()
	sctx := ctx.NewSchemaCtx(data, destPtr, path, v.getType())
	defer sctx.Free()
	v.process(sctx)

	return errs.List
}

func (v *DynamicStructSchema) process(ctx *p.SchemaCtx) {

	var dataProv p.DataProvider
	// 2. cast data as DataProvider
	newDp, err := p.TryNewAnyDataProvider(ctx.Data, ctx.Tag)
	if err != nil {
		ctx.AddIssue(ctx.IssueFromCoerce(err))
		return
	}
	dataProv = newDp

	// 3. Process / validate struct fields
	structRefVal := reflect.ValueOf(ctx.ValPtr)
	kind := structRefVal.Kind()
	if !structRefVal.IsValid() || (kind != reflect.Pointer && kind != reflect.Interface) {
		// We have to go directly to the exec context as that is what formats. We cannot use ctx because it will try to catch the issue and this is an uncatchable issue
		// since we cannot set the value as its not a pointer to struct
		ctx.ExecCtx.AddIssue(ctx.IssueFromInvalidType("pointer to struct", ctx.ValPtr, "processing a struct schema"))
		return
	}
	structVal := structRefVal.Elem()
	if !structVal.IsValid() || structVal.Kind() != reflect.Struct || (v.model != nil && structVal.Type() != v.model) {
		// We have to go directly to the exec context as that is what formats. We cannot use ctx because it will try to catch the issue and this is an uncatchable issue
		// since we cannot set the value as its not a struct
		ctx.ExecCtx.AddIssue(ctx.IssueFromInvalidType("struct", ctx.ValPtr, "processing a struct schema"))
		return
	}
	subCtx := ctx.NewSchemaCtx(ctx.Data, ctx.ValPtr, ctx.Path, v.getType())
	defer subCtx.Free()
	var tracker *p.KeyTracker
	if v.strict != nil {
		tracker = p.NewKeyTracker(dataProv)
		dataProv = tracker
	}
	parentTag := ctx.Tag
	ctx.Tag = dataProv.Tag()
	for field := range v.allFields {
		processor := field.schema
		fieldMeta, ok := field.resolve(structVal.Type())
		if !ok {
			ctx.AddIssue(ctx.IssueFromMissingStructField(structFieldName(field.name)))
			continue
		}
		destPtr := structVal.FieldByIndex(fieldMeta.Index).Addr().Interface()
		subValue, fieldKey := dataProv.GetByField(fieldMeta, field.name)
		subCtx.Data = subValue
		subCtx.ValPtr = destPtr
		subCtx.Path.Push(&fieldKey)
		subCtx.DType = processor.getType()
		subCtx.Exit = false
		subCtx.CanCatch = false
		processor.process(subCtx)
		subCtx.Path.Pop()
	}
	ctx.Tag = parentTag

	if tracker != nil {
		v.checkStrict(ctx, structVal.Type(), tracker)
		tracker.Free()
	}

	for _, processor := range v.processors {
		ctx.Processor = processor
		processor.ZProcess(ctx.ValPtr, ctx)
		if ctx.Exit {
			// Catch here
			return
		}
	}

}

// Returns the struct field name for a shape key by uppercasing its first letter
func structFieldName(key string) string {
	if key[0] >= 'a' && key[0] <= 'z' {
		var b [32]byte // Use a size that fits your max key length
		copy(b[:], key)
		b[0] -= 32
		return string(b[:len(key)])
	}
	return key
}

// Validate a struct pointer given the struct schema. Usage:
// userSchema.Validate(&User, ...options)
func (v *DynamicStructSchema) Validate(dataPtr any, options ...ExecOption) ZogIssueList {
	errs := p.NewErrsList()
	defer errs.Free()
	ctx := p.NewExecCtx(errs, conf.IssueFormatter)
	defer ctx.Free()
	for _, opt := range options {
		opt(ctx)
	}
	path := p.NewPathBuilder()
	defer path.Free()
	sctx := ctx.NewSchemaCtx(dataPtr, dataPtr, path, v.getType())
	defer sctx.Free()
	v.validate(sctx)

	return errs.List
}

// Internal function to validate the data
func (v *DynamicStructSchema) validate(ctx *p.SchemaCtx) {
	structRefVal := reflect.ValueOf(ctx.ValPtr)
	if !structRefVal.IsValid() || structRefVal.Kind() != reflect.Pointer {
		// We have to go directly to the exec context as that is what formats. We cannot use ctx because it will try to catch the issue and this is an uncatchable issue
		// since we cannot set the value as its not a pointer to struct
		ctx.ExecCtx.AddIssue(ctx.IssueFromInvalidType("pointer to struct", ctx.ValPtr, "validating a struct schema"))
		return
	}
	refVal := structRefVal.Elem()
	if !refVal.IsValid() || refVal.Kind() != reflect.Struct || (v.model != nil && refVal.Type() != v.model) {
		// We have to go directly to the exec context as that is what formats. We cannot use ctx because it will try to catch the issue and this is an uncatchable issue
		// since we cannot set the value as its not a struct
		ctx.ExecCtx.AddIssue(ctx.IssueFromInvalidType("struct", ctx.ValPtr, "validating a struct schema"))
		return
	}

	// 2. cast data to string & handle default/required

	// 3.1 tests for struct fields
	subCtx := ctx.NewSchemaCtx(ctx.Data, ctx.ValPtr, ctx.Path, v.getType())
	defer subCtx.Free()
	for field := range v.allFields {
		fieldKey := field.name
		schema := field.schema
		fieldMeta, ok := field.resolve(refVal.Type())
		if !ok {
			panic(fmt.Sprintf("Struct is missing expected schema key: %s", structFieldName(field.name)))
		}
		destPtr := refVal.FieldByIndex(fieldMeta.Index).Addr().Interface()
		fieldTag, ok := fieldMeta.Tag.Lookup(zconst.ZogTag)
		if ok {
			fieldKey = fieldTag
		}
		subCtx.Data = destPtr
		subCtx.ValPtr = destPtr
		subCtx.Path.Push(&fieldKey)
		subCtx.DType = schema.getType()
		subCtx.Exit = false
		subCtx.CanCatch = false
		schema.validate(subCtx)
		subCtx.Path.Pop()
	}

	for _, processor := range v.processors {
		ctx.Processor = processor
		processor.ZProcess(ctx.ValPtr, ctx)
		if ctx.Exit {
			// Catch here
			return
		}
	}
}

// Adds posttransform function to schema
func (v *DynamicStructSchema) Transform(transform Transform[any]) *DynamicStructSchema {
	v.processors = append(v.processors, &p.TransformProcessor[any]{Transform: p.Transform[any](transform)})
	return v
}

// ! MODIFIERS

// Deprecated: structs are not required or optional. They pass through to the fields. If you want to say that an entire struct may not exist you should use z.Ptr(z.Struct(...))
// This now is a noop. But I believe most people expect it to work how it does now.
// marks field as required
func (v *DynamicStructSchema) Required(options ...TestOption) *DynamicStructSchema {
	return v
}

// Deprecated: structs are not required or optional. They pass through to the fields. If you want to say that an entire struct may not exist you should use z.Ptr(z.Struct(...))
// marks field as optional
func (v *DynamicStructSchema) Optional() *DynamicStructSchema {
	return v
}

// Rejects input keys that are not in the shape, like Zod's .strict(). Only applies to Parse with map-like data (maps, zhttp, zjson)
func (v *DynamicStructSchema) Strict(options ...TestOption) *DynamicStructSchema {
	t := p.Test[any]{
		IssueCode: zconst.IssueCodeUnrecognizedKeys,
	}
	for _, opt := range options {
		opt(&t)
	}
	v.strict = &t
	return v
}

// // sets the default value
// func (v *DynamicStructSchema) Default(val any) *DynamicStructSchema {
// 	v.defaultVal = val
// 	return v
// }

// // sets the catch value (i.e the value to use if the validation fails)
// func (v *DynamicStructSchema) Catch(val any) *DynamicStructSchema {
// 	v.catch = val
// 	return v
// }

// ! VALIDATORS
// custom test function call it -> schema.Test(t z.Test)
func (v *DynamicStructSchema) Test(t Test[any]) *DynamicStructSchema {
	x := p.Test[any](t)
	v.processors = append(v.processors, &x)
	return v
}

// Create a custom test function for the schema. This is similar to Zod's `.refine()` method.
func (v *DynamicStructSchema) TestFunc(testFunc BoolTFunc[any], options ...TestOption) *DynamicStructSchema {
	test := p.NewTestFunc("", p.BoolTFunc[any](testFunc), options...)
	v.Test(Test[any](*test))
	return v
}
