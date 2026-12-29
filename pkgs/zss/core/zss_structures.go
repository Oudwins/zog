package zsscore // Zog Schema Specification

import (
	"strconv"

	"github.com/Oudwins/zog/zconst"
)

// ZSSRootRef references the document root schema.
const ZSSRootRef = "#/root"

func ZSSRefFromKey(key int) string {
	return "#/$defs/" + ZSSDefKeyFromKey(key)
}

func ZSSDefKeyFromKey(key int) string {
	return "schema" + strconv.Itoa(key)
}

//go:generate go run ../../../cmd/gen/shapes -dir ../schema
type ZSSDocument struct {
	URI  ZSSSchemaVersion      `json:"$schema"` // URL to ZSS Json Schema file(e.g., "https://zog.dev/zss/0.0.1/schema.json")
	Root *ZSSSchema            `json:"root"`
	Defs map[string]*ZSSSchema `json:"$defs,omitempty"`
}

//go:generate go run ../../../cmd/gen/shapes -dir ../schema
type ZSSProcessor struct {
	Kind        zconst.ZogProcessor `json:"kind" zog:"kind"` // "test", "transform"
	Test        *ZSSTest            `json:"test" zog:"test"`
	Transformer *ZSSTransformer     `json:"transformer" zog:"transformer"`
}

//go:generate go run ../../../cmd/gen/shapes -dir ../schema
type ZSSTest struct {
	ID        zconst.ZogIssueCode `json:"id"` // issue code
	Message   string              `json:"message" zog:"message"`
	IssuePath []string            `json:"issuePath" zog:"issuePath"`
	Params    map[string]any      `json:"params" zog:"params"`
}

//go:generate go run ../../../cmd/gen/shapes -dir ../schema
type ZSSTransformer struct {
	ID zconst.ZogTransformID `json:"id"`
}

//go:generate go run ../../../cmd/gen/shapes -dir ../schema
type ZSSGoType struct {
	PkgPath string `json:"pkgPath" zog:"pkgPath"` // Package path, empty for builtins
	Name    string `json:"name" zog:"name"`       // Type name, may be empty for unnamed types
	Display string `json:"display" zog:"display"` // Full type string (e.g., "*mypkg.User", "[]string")
}

//go:generate go run ../../../cmd/gen/shapes -dir ../schema
type ZSSFieldMeta struct {
	Tags string `json:"tags,omitempty" zog:"tags"`
}

//go:generate go run ../../../cmd/gen/shapes -dir ../schema
type ZSSExtension struct {
	URI     string `json:"uri"`
	Content any    `json:"content,omitempty"`
}

//go:generate go run ../../../cmd/gen/shapes -dir ../schema
type ZSSSchema struct {
	Ref          *string                 `json:"$ref,omitempty"`
	Kind         zconst.ZogType          `json:"kind,omitempty"` // one of the first party ZogTypes or a custom one with an extension
	Extension    *ZSSExtension           `json:"extension,omitempty"`
	GoTypes      []ZSSGoType             `json:"goTypes,omitempty" zog:"goTypes"` // Type metadata
	Format       *string                 `json:"format,omitempty" zog:"format"`   // Used for time.Time schemas only right now. (Only if ZSS Exhaustive Metadata is enabled)
	Processors   []ZSSProcessor          `json:"processors,omitempty" zog:"processors"`
	Fields       map[string]*ZSSSchema   `json:"fields,omitempty" zog:"fields"`       // struct only
	FieldMeta    map[string]ZSSFieldMeta `json:"fieldMeta,omitempty" zog:"fieldMeta"` // struct only
	Element      *ZSSSchema              `json:"element,omitempty" zog:"element"`     // ptr, slice, preprocess, boxed
	Key          *ZSSSchema              `json:"key,omitempty" zog:"key"`             // map only
	Value        *ZSSSchema              `json:"value,omitempty" zog:"value"`         // map only
	Children     []*ZSSSchema            `json:"children,omitempty" zog:"children"`   // union only
	Required     *ZSSTest                `json:"required,omitempty" zog:"required"`
	Strict       *ZSSTest                `json:"strict,omitempty" zog:"strict"` // struct only
	DefaultValue any                     `json:"defaultValue,omitempty" zog:"defaultValue"`
	CatchValue   any                     `json:"catchValue,omitempty" zog:"catchValue"`
}
