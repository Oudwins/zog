package zssschema

import (
	"testing"

	zss "github.com/Oudwins/zog/pkgs/zss/core"
	"github.com/Oudwins/zog/zconst"
	"github.com/stretchr/testify/assert"
)

func TestZSSGoTypeSchemaParseMap(t *testing.T) {
	var dest zss.ZSSGoType
	input := map[string]any{"display": "time.Time", "name": "Time", "pkgPath": "time"}
	assert.Empty(t, ZSSGoTypeSchema.Parse(input, &dest))
	assert.Equal(t, zss.ZSSGoType{Display: "time.Time", Name: "Time", PkgPath: "time"}, dest)
}

func TestZSSSchemaSchemaParseMap(t *testing.T) {
	var dest zss.ZSSSchema
	input := map[string]any{
		"Kind":         "string",
		"required":     map[string]any{"ID": "required", "message": "missing"},
		"defaultValue": "fallback",
	}
	assert.Empty(t, ZSSSchemaSchema.Parse(input, &dest))
	assert.Equal(t, &zss.ZSSTest{ID: "required", Message: "missing"}, dest.Required)
	assert.Equal(t, "fallback", dest.DefaultValue)
}

func TestNilFields(t *testing.T) {
	x := zss.ZSSSchema{Kind: zconst.TypeStruct, Fields: map[string]*zss.ZSSSchema{
		"Field1": nil,
	}, FieldMeta: map[string]zss.ZSSFieldMeta{}}

	errs := ZSSSchemaSchema.Validate(&x)
	assert.NotEmpty(t, errs)
}

func TestStructStrictValid(t *testing.T) {
	x := zss.ZSSSchema{
		Kind:      zconst.TypeStruct,
		Fields:    map[string]*zss.ZSSSchema{},
		FieldMeta: map[string]zss.ZSSFieldMeta{},
		Strict:    &zss.ZSSTest{ID: zconst.IssueCodeUnrecognizedKeys, Message: "no extra keys"},
	}

	errs := ZSSSchemaSchema.Validate(&x)
	assert.Empty(t, errs)
}

func TestStructStrictInvalid(t *testing.T) {
	x := zss.ZSSSchema{
		Kind:      zconst.TypeStruct,
		Fields:    map[string]*zss.ZSSSchema{},
		FieldMeta: map[string]zss.ZSSFieldMeta{},
		Strict:    &zss.ZSSTest{},
	}

	errs := ZSSSchemaSchema.Validate(&x)
	assert.NotEmpty(t, errs)
}
