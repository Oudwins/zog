package zog

import (
	"reflect"

	"github.com/Oudwins/zog/conf"
	p "github.com/Oudwins/zog/pkgs/internals"
	"github.com/Oudwins/zog/pkgs/internals/weakmap"
	"github.com/Oudwins/zog/zconst"
)

var _ SchemaFor[*string] = &PointerSchema[string]{}

// DynamicPointerSchema is a pointer to a schema with an unbound destination.
type DynamicPointerSchema = PointerSchema[dynamic]

type PointerSchema[T any] struct {
	schema   SchemaFor[T]
	required *p.Test[any]
	// postTransforms []PostTransform
	// defaultVal     *any
	// catch          *any
}

func (v *PointerSchema[T]) getType() zconst.ZogType {
	// return zconst.TypePtr
	return v.schema.getType()
}

func (v *PointerSchema[T]) setCoercer(c conf.CoercerFunc) {
	v.schema.setCoercer(c)
}

func (v *PointerSchema[T]) metaRef() weakmap.Ref {
	return weakmap.NewRef(v)
}

// Ptr creates a pointer ZogSchema
//
//go:noinline
func Ptr[T any](schema SchemaFor[T]) *PointerSchema[T] {
	// noinline forces a heap allocation. Go 1.24 cannot make weak pointers to static values, which metadata needs.
	return &PointerSchema[T]{
		schema: schema,
	}
}

// Parse the data into the destination pointer
func (v *PointerSchema[T]) Parse(data any, dest **T, options ...ExecOption) ZogIssueList {
	errs := p.NewErrsList()
	defer errs.Free()
	ctx := p.NewExecCtx(errs, conf.IssueFormatter)
	defer ctx.Free()
	for _, opt := range options {
		opt(ctx)
	}
	path := p.NewPathBuilder()
	defer path.Free()
	sctx := ctx.NewSchemaCtx(data, dest, path, v.getType())
	defer sctx.Free()
	v.process(sctx)

	return errs.List
}

func (v *PointerSchema[T]) process(ctx *p.SchemaCtx) {

	// TODO this is a mess. But couldn't figure out a simple way to support top level optional structs without doing this.
	// Companion code to this codde is in struct.go > process
	subCtx := ctx.NewSchemaCtx(ctx.Data, ctx.ValPtr, ctx.Path, v.schema.getType())
	defer subCtx.Free()
	_, isEmptyStruct := ctx.Data.(*p.EmptyDataProvider)
	// End of messy code

	isZero := p.IsParseZeroValue(ctx.Data, ctx) || isEmptyStruct
	if isZero {
		if v.required != nil {
			// We set the destination type to the schema type because pointer doesn't have any issue messages. They pass through to the schema type
			ctx.AddIssue(ctx.IssueFromTest(v.required, ctx.Data).SetDType(v.schema.getType()))
		}
		return
	}
	rv := reflect.ValueOf(ctx.ValPtr)
	if !rv.IsValid() || rv.Kind() != reflect.Pointer {
		// We have to go directly to the exec context as that is what formats. We cannot use ctx because it will try to catch the issue and this is an uncatchable issue
		// since we cannot set the value as its not a pointer
		ctx.ExecCtx.AddIssue(ctx.IssueFromInvalidType("pointer", ctx.ValPtr, "processing a pointer schema"))
		return
	}
	destPtr := rv.Elem()
	if !destPtr.IsValid() || destPtr.Kind() != reflect.Pointer {
		// We have to go directly to the exec context as that is what formats. We cannot use ctx because it will try to catch the issue and this is an uncatchable issue
		// since we cannot set the value as its not a pointer
		ctx.ExecCtx.AddIssue(ctx.IssueFromInvalidType("pointer", ctx.ValPtr, "processing a pointer schema"))
		return
	}
	if destPtr.IsNil() {
		// this sets the primitive also
		newVal := reflect.New(destPtr.Type().Elem())
		// this generates a new nil pointer
		//newVal := reflect.Zero(destPtr.Type())
		destPtr.Set(newVal)
	}
	di := destPtr.Interface()
	subCtx.ValPtr = di
	v.schema.process(subCtx)
}

// Validates a pointer pointer
func (v *PointerSchema[T]) Validate(data **T, options ...ExecOption) ZogIssueList {
	errs := p.NewErrsList()
	defer errs.Free()
	ctx := p.NewExecCtx(errs, conf.IssueFormatter)
	defer ctx.Free()
	for _, opt := range options {
		opt(ctx)
	}
	path := p.NewPathBuilder()
	defer path.Free()
	sctx := ctx.NewValidateSchemaCtx(data, path, v.getType())
	defer sctx.Free()
	v.validate(sctx)
	return errs.List
}

func (v *PointerSchema[T]) validate(ctx *p.SchemaCtx) {
	rv := reflect.ValueOf(ctx.ValPtr)
	if rv.Kind() != reflect.Pointer || rv.IsNil() {
		// We have to go directly to the exec context as that is what formats. We cannot use ctx because it will try to catch the issue and this is an uncatchable issue
		// since we cannot set the value as its not a pointer
		ctx.ExecCtx.AddIssue(ctx.IssueFromInvalidType("pointer", ctx.ValPtr, "validating a pointer schema"))
		return
	}
	destPtr := rv.Elem()
	if destPtr.IsNil() {
		if v.required != nil {
			// We set the destination type to the schema type because pointer doesn't have any issue messages. They pass through to the schema type
			ctx.AddIssue(ctx.IssueFromTest(v.required, ctx.Data).SetDType(v.schema.getType()))
		}
		return
	}
	di := destPtr.Interface()
	ctx.ValPtr = di
	subCtx := ctx.NewValidateSchemaCtx(di, ctx.Path, v.schema.getType())
	defer subCtx.Free()
	v.schema.validate(subCtx)
}

// Validate Existing Pointer

func (v *PointerSchema[T]) NotNil(options ...TestOption) *PointerSchema[T] {
	r := p.Test[any]{
		IssueCode: zconst.IssueCodeNotNil,
	}
	for _, opt := range options {
		opt(&r)
	}
	v.required = &r
	return v
}
