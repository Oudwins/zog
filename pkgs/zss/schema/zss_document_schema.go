package zssschema

import (
	z "github.com/Oudwins/zog"
	zsscore "github.com/Oudwins/zog/pkgs/zss/core"
	"github.com/Oudwins/zog/zconst"
)

//go:generate go run ../../../cmd/zog ssg -from ../core -type ZSSGoType,ZSSFieldMeta,ZSSTransformer,ZSSTest,ZSSProcessor,ZSSExtension,ZSSSchema,ZSSDocument -output shapes_gen.go

// ZSSGoTypeSchema defines the schema for ZSSGoType
var ZSSGoTypeSchema = z.Struct(ZSSGoTypeShape{
	PkgPath: z.String(),
	Name:    z.String(),
	Display: z.String().Required(),
})

var ZSSFieldMetaSchema = z.Struct(ZSSFieldMetaShape{
	Tags: z.String(),
})

// ZSSTransformerSchema defines the schema for ZSSTransformer
var ZSSTransformerSchema = z.Struct(ZSSTransformerShape{
	ID: z.String().Required(),
})

// ZSSTestSchema defines the schema for ZSSTest
var ZSSTestSchema = z.Struct(ZSSTestShape{
	ID:        z.String().Required(),
	Message:   z.String().Required(),
	IssuePath: z.Slice(z.String()),
	Params:    z.EXPERIMENTAL_MAP(z.String(), z.EXPERIMENTAL_ANY()),
})

// ZSSProcessorSchema defines the schema for ZSSProcessor
var ZSSProcessorSchema = z.Struct(ZSSProcessorShape{
	Kind:        z.String().Required(),
	Test:        z.Ptr(ZSSTestSchema),
	Transformer: z.Ptr(ZSSTransformerSchema),
})

var ZSSCustomTestSchema = z.Struct(ZSSTestShape{
	ID:        z.String(),
	Message:   z.String(),
	IssuePath: z.Slice(z.String()),
	Params:    z.EXPERIMENTAL_MAP(z.String(), z.EXPERIMENTAL_ANY()),
})

var ZSSCustomProcessorSchema = z.Struct(ZSSProcessorShape{
	Kind: z.StringLike[zconst.ZogProcessor]().OneOf([]zconst.ZogProcessor{zconst.ZogProcessorTest}),
	Test: z.Ptr(ZSSCustomTestSchema).NotNil(),
})

// ZSSExtensionSchema defines the schema for ZSSExtension.
var ZSSExtensionSchema = z.Struct(ZSSExtensionShape{
	URI:     URISchema,
	Content: z.EXPERIMENTAL_ANY(),
})

var zssKind = func(k zconst.ZogType) *z.StringSchema[zconst.ZogType] {
	return z.StringLike[zconst.ZogType]().OneOf([]zconst.ZogType{k})

}

// ZSSSchemaSchema defines the schema for ZSSSchema.
// Note: defaultValue and catchValue are intentionally loose because ZSS allows arbitrary values.
var ZSSSchemaSchema = z.EXPERIMENTAL_RECURSIVE(func(self z.UnionSelf[zsscore.ZSSSchema]) *z.UnionSchema[zsscore.ZSSSchema] {
	nested := self()
	ref := z.Struct(ZSSSchemaShape{
		Ref: z.Ptr(z.String().Required().Min(1)).NotNil(),
	})

	str := z.Struct(ZSSSchemaShape{
		Kind:         zssKind(zconst.TypeString),
		Processors:   z.Slice(ZSSProcessorSchema),
		GoTypes:      z.Slice(ZSSGoTypeSchema),
		Required:     z.Ptr(ZSSTestSchema),
		DefaultValue: z.EXPERIMENTAL_ANY(),
		CatchValue:   z.EXPERIMENTAL_ANY(),
	})

	num := z.Struct(ZSSSchemaShape{
		Kind:         zssKind(zconst.TypeNumber),
		Processors:   z.Slice(ZSSProcessorSchema),
		GoTypes:      z.Slice(ZSSGoTypeSchema),
		Required:     z.Ptr(ZSSTestSchema),
		DefaultValue: z.EXPERIMENTAL_ANY(),
		CatchValue:   z.EXPERIMENTAL_ANY(),
	})
	// bool
	bl := z.Struct(ZSSSchemaShape{
		Kind:         zssKind(zconst.TypeBool),
		Processors:   z.Slice(ZSSProcessorSchema),
		GoTypes:      z.Slice(ZSSGoTypeSchema),
		Required:     z.Ptr(ZSSTestSchema),
		DefaultValue: z.EXPERIMENTAL_ANY(),
		CatchValue:   z.EXPERIMENTAL_ANY(),
	})

	// time
	tm := z.Struct(ZSSSchemaShape{
		Kind:         zssKind(zconst.TypeTime),
		Format:       z.Ptr(z.String()),
		Processors:   z.Slice(ZSSProcessorSchema),
		GoTypes:      z.Slice(ZSSGoTypeSchema),
		Required:     z.Ptr(ZSSTestSchema),
		DefaultValue: z.EXPERIMENTAL_ANY(),
		CatchValue:   z.EXPERIMENTAL_ANY(),
	})

	list := z.Struct(ZSSSchemaShape{
		Kind:         zssKind(zconst.TypeSlice),
		Processors:   z.Slice(ZSSProcessorSchema),
		GoTypes:      z.Slice(ZSSGoTypeSchema),
		Element:      z.Ptr(nested).NotNil(),
		Required:     z.Ptr(ZSSTestSchema),
		DefaultValue: z.EXPERIMENTAL_ANY(),
		CatchValue:   z.EXPERIMENTAL_ANY(),
	})

	mp := z.Struct(ZSSSchemaShape{
		Kind:         zssKind(zconst.TypeMap),
		Processors:   z.Slice(ZSSProcessorSchema),
		GoTypes:      z.Slice(ZSSGoTypeSchema),
		Key:          z.Ptr(nested).NotNil(),
		Value:        z.Ptr(nested).NotNil(),
		Required:     z.Ptr(ZSSTestSchema),
		DefaultValue: z.EXPERIMENTAL_ANY(),
		CatchValue:   z.EXPERIMENTAL_ANY(),
	})

	strct := z.Struct(ZSSSchemaShape{
		Kind:         zssKind(zconst.TypeStruct),
		Processors:   z.Slice(ZSSProcessorSchema),
		GoTypes:      z.Slice(ZSSGoTypeSchema),
		Required:     z.Ptr(ZSSTestSchema),
		Strict:       z.Ptr(ZSSTestSchema),
		DefaultValue: z.EXPERIMENTAL_ANY(),
		Fields:       z.EXPERIMENTAL_MAP(z.String(), z.Ptr(nested).NotNil()),
		FieldMeta:    z.EXPERIMENTAL_MAP(z.String(), ZSSFieldMetaSchema),
	})

	ptr := z.Struct(ZSSSchemaShape{
		Kind:     zssKind(zconst.TypePtr),
		Element:  z.Ptr(nested).NotNil(),
		GoTypes:  z.Slice(ZSSGoTypeSchema),
		Required: z.Ptr(ZSSTestSchema),
	})

	custom := z.Struct(ZSSSchemaShape{
		Kind:       zssKind(zconst.TypeCustom),
		GoTypes:    z.Slice(ZSSGoTypeSchema),
		Processors: z.Slice(ZSSCustomProcessorSchema),
	})

	preprocess := z.Struct(ZSSSchemaShape{
		Kind:    zssKind(zconst.TypePreprocess),
		Element: z.Ptr(nested).NotNil(),
		GoTypes: z.Slice(ZSSGoTypeSchema),
	})

	boxed := z.Struct(ZSSSchemaShape{
		Kind:    zssKind(zconst.TypeBoxed),
		Element: z.Ptr(nested).NotNil(),
		GoTypes: z.Slice(ZSSGoTypeSchema),
	})

	anySchema := z.Struct(ZSSSchemaShape{
		Kind:         zssKind(zconst.TypeAny),
		Processors:   z.Slice(ZSSProcessorSchema),
		Required:     z.Ptr(ZSSTestSchema),
		DefaultValue: z.EXPERIMENTAL_ANY(),
		CatchValue:   z.EXPERIMENTAL_ANY(),
	})

	union := z.Struct(ZSSSchemaShape{
		Kind: zssKind(zconst.TypeUnion),
		// removed min 2 from here because we can't enforce it nicely via api and not an issue (beyond performance if people use it for a 1 or 0 schema union)
		Children: z.Slice(z.Ptr(nested).NotNil()).Required(),
	})

	extended := z.Struct(ZSSSchemaShape{
		Kind:      zssKind("extension"),
		Extension: z.Ptr(ZSSExtensionSchema).NotNil(),
	})

	return z.EXPERIMENTAL_UNION([]z.SchemaFor[zsscore.ZSSSchema]{
		union, ref, str, num, bl, tm, list, mp, strct, ptr, custom, preprocess, boxed, anySchema, extended,
	})
})

var URISchema = z.String().Match(zsscore.ZSS_URI_REGEX).Required()

// ZSSDocumentSchema defines the schema for ZSSDocument
var ZSSDocumentSchema = z.Struct(ZSSDocumentShape{
	URI:  URISchema, // $Schema
	Root: z.Ptr(ZSSSchemaSchema).NotNil(),
	Defs: z.EXPERIMENTAL_MAP(z.String(), z.Ptr(ZSSSchemaSchema)),
})
