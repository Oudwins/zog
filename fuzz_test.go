package zog_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/url"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	z "github.com/Oudwins/zog"
	"github.com/Oudwins/zog/parsers/zjson"
	"github.com/Oudwins/zog/zconst"
)

// These targets check that running a valid schema and formatting its issues never panics, whatever the input.
// They only use the public API.
// The first argument is decoded into a schema and the second into its input, so the fuzzer can mutate them separately.
// Only build schemas that match their destination: panicking on a misconfigured schema is documented behavior.
// Self-referencing inputs are not generated, they overflow the stack.

func FuzzParse(f *testing.F) {
	f.Add([]byte{}, []byte{})
	f.Fuzz(func(t *testing.T, schema, input []byte) {
		s := &fuzzSrc{schema}
		n, opts := genRoot(s), genExecOptions(s)
		data := genParseInput(&fuzzSrc{input})
		dest := reflect.New(n.typ).Interface()
		n.run(t, data, func() z.ZogIssueList { return n.parse(data, dest, opts...) })
	})
}

func FuzzValidate(f *testing.F) {
	f.Add([]byte{}, []byte{})
	f.Fuzz(func(t *testing.T, schema, input []byte) {
		s := &fuzzSrc{schema}
		n, opts := genRoot(s), genExecOptions(s)
		v := reflect.New(n.typ)
		fillValue(&fuzzSrc{input}, v.Elem(), 6)
		dest := v.Interface()
		n.run(t, dest, func() z.ZogIssueList { return n.validate(dest, opts...) })
	})
}

// fuzzSrc turns fuzz bytes into choices. Once empty it always returns 0, so generation ends.
type fuzzSrc struct{ b []byte }

func (s *fuzzSrc) byte() byte {
	if len(s.b) == 0 {
		return 0
	}
	c := s.b[0]
	s.b = s.b[1:]
	return c
}

func (s *fuzzSrc) n(n int) int { return int(s.byte()) % n }

func (s *fuzzSrc) bool() bool { return s.byte()&1 == 1 }

func (s *fuzzSrc) str() string {
	n := min(s.n(12), len(s.b))
	v := string(s.b[:n])
	s.b = s.b[n:]
	return v
}

func (s *fuzzSrc) int() int64 {
	return []int64{0, math.MaxInt64, math.MinInt64, int64(int8(s.byte()))}[s.n(4)]
}

func (s *fuzzSrc) float() float64 {
	return []float64{0, 1.5, math.NaN(), math.Inf(1), math.Inf(-1), math.MaxFloat64, float64(s.byte())}[s.n(7)]
}

func (s *fuzzSrc) err() error {
	if s.bool() {
		return errors.New(s.str())
	}
	return nil
}

// ! SCHEMAS

// fuzzNode is a schema and the destination type it is valid for.
type fuzzNode struct {
	schema z.ZogSchema
	typ    reflect.Type
	// The schema's own methods. Nil if they can't take a pointer to typ, like for a slice of dynamic structs.
	// Those schemas are only usable as a field of another struct.
	parse    func(data, dest any, opts ...z.ExecOption) z.ZogIssueList
	validate func(dest any, opts ...z.ExecOption) z.ZogIssueList
}

func newNode[T any](schema z.SchemaFor[T], typ reflect.Type) fuzzNode {
	n := fuzzNode{schema: schema, typ: typ}
	if typ == reflect.TypeFor[T]() {
		v := schema.(interface {
			Parse(data any, dest *T, opts ...z.ExecOption) z.ZogIssueList
			Validate(dest *T, opts ...z.ExecOption) z.ZogIssueList
		})
		n.parse = func(data, dest any, opts ...z.ExecOption) z.ZogIssueList { return v.Parse(data, dest.(*T), opts...) }
		n.validate = func(dest any, opts ...z.ExecOption) z.ZogIssueList { return v.Validate(dest.(*T), opts...) }
	} else if v, ok := any(schema).(interface {
		Parse(data any, dest any, opts ...z.ExecOption) z.ZogIssueList
		Validate(dest any, opts ...z.ExecOption) z.ZogIssueList
	}); ok {
		n.parse, n.validate = v.Parse, v.Validate
	}
	return n
}

func (n fuzzNode) run(t *testing.T, input any, exec func() z.ZogIssueList) {
	finished := false
	defer func() {
		if !finished { // don't recover, that would hide where the panic came from
			t.Logf("schema: %T\ndestination: %s\ninput: %#v", n.schema, n.typ, input)
		}
	}()
	issues := exec()
	z.Issues.Flatten(issues)
	z.Issues.GroupByFlattenedPath(issues)
	z.Issues.Treeify(issues)
	z.Issues.Prettify(issues)
	z.Issues.Collect(issues)
	finished = true
}

func genRoot(s *fuzzSrc) fuzzNode {
	n := genSchema(s, 3)
	if n.parse == nil {
		typ := reflect.StructOf([]reflect.StructField{{Name: "A", Type: n.typ}})
		return newNode(z.Struct(z.Shape{"a": n.schema}), typ)
	}
	return n
}

func genSchema(s *fuzzSrc, depth int) fuzzNode {
	if depth == 0 {
		return genTyped(s)
	}
	switch s.n(5) {
	case 0, 1:
		v, typ := genDynamicStruct(s, depth)
		return nest(s, typ, v, v)
	case 2:
		n := genSchema(s, depth-1)
		v := z.EXPERIMENTAL_UNION_DYNAMIC([]z.ZogSchema{n.schema, n.schema})
		return nest(s, n.typ, v, v)
	default:
		return genTyped(s)
	}
}

// genTyped builds a schema whose destination is known at compile time.
func genTyped(s *fuzzSrc) fuzzNode {
	switch s.n(20) {
	case 0:
		return nestTyped(s, genString(s, z.String), genString(s, z.String))
	case 1:
		return nestTyped(s, genString(s, z.StringLike[fuzzString]), genString(s, z.StringLike[fuzzString]))
	case 2:
		return nestTyped(s, genNumber(s, z.Int), genNumber(s, z.Int))
	case 3:
		return nestTyped(s, genNumber(s, z.Int32), genNumber(s, z.Int32))
	case 4:
		return nestTyped(s, genNumber(s, z.Int64), genNumber(s, z.Int64))
	case 5:
		return nestTyped(s, genNumber(s, z.IntLike[int8]), genNumber(s, z.IntLike[int8]))
	case 6:
		return nestTyped(s, genNumber(s, z.Uint), genNumber(s, z.Uint))
	case 7:
		return nestTyped(s, genNumber(s, z.UintLike[uint8]), genNumber(s, z.UintLike[uint8]))
	case 8:
		return nestTyped(s, genNumber(s, z.Float32), genNumber(s, z.Float32))
	case 9:
		return nestTyped(s, genNumber(s, z.Float64), genNumber(s, z.Float64))
	case 10:
		return nestTyped(s, genNumber(s, z.FloatLike[fuzzFloat]), genNumber(s, z.FloatLike[fuzzFloat]))
	case 11:
		return nestTyped(s, genBool(s, z.Bool), genBool(s, z.Bool))
	case 12:
		return nestTyped(s, genBool(s, z.BoolLike[fuzzBool]), genBool(s, z.BoolLike[fuzzBool]))
	case 13:
		return nestTyped(s, genTime(s), genTime(s))
	case 14:
		return nestTyped(s, genAny(s), genAny(s))
	case 15:
		return nestTyped(s, genPreprocess(s), genPreprocess(s))
	case 16:
		return nestTyped(s, genBoxed(s), genBoxed(s))
	case 17:
		return nestTyped(s, z.CustomFunc(genBoolFunc[*fuzzBox](s), genTestOptions(s)...), genTypedStruct(s))
	case 18:
		return nestTyped(s, genTypedStruct(s), genTypedStruct(s))
	default:
		return nestTyped(s, genRecursive(s), genRecursive(s))
	}
}

func nestTyped[T any](s *fuzzSrc, a, b z.SchemaFor[T]) fuzzNode {
	return nest(s, reflect.TypeFor[T](), a, b)
}

// nest randomly wraps a schema in up to two containers. a and b are two schemas for the same destination.
// The second level is its own function because Go does not allow a generic function to call itself with a bigger type.
func nest[T any](s *fuzzSrc, typ reflect.Type, a, b z.SchemaFor[T]) fuzzNode {
	switch s.n(8) {
	case 0:
		return nestInner(s, reflect.SliceOf(typ), genSlice(s, typ, a), genSlice(s, typ, b))
	case 1:
		return nestInner(s, reflect.PointerTo(typ), genPtr(s, a), genPtr(s, b))
	case 2:
		return nestInner(s, reflect.MapOf(reflect.TypeFor[string](), typ), genMap(s, typ, genString(s, z.String), a), genMap(s, typ, genString(s, z.String), b))
	case 3:
		u := z.EXPERIMENTAL_UNION(z.Group(a, b))
		return nestInner(s, typ, u, u)
	default:
		return newNode(a, typ)
	}
}

func nestInner[T any](s *fuzzSrc, typ reflect.Type, a, b z.SchemaFor[T]) fuzzNode {
	switch s.n(8) {
	case 0:
		return newNode(genSlice(s, typ, a), reflect.SliceOf(typ))
	case 1:
		return newNode(genPtr(s, a), reflect.PointerTo(typ))
	case 2:
		return newNode(genMap(s, typ, genNumber(s, z.Float64), a), reflect.MapOf(reflect.TypeFor[float64](), typ))
	case 3:
		return newNode(z.EXPERIMENTAL_UNION(z.Group(a, b)), typ)
	default:
		return newNode(a, typ)
	}
}

func genString[T ~string](s *fuzzSrc, create func(...z.SchemaOption) *z.StringSchema[T]) *z.StringSchema[T] {
	v := create(genSchemaOptions[T](s)...)
	for range s.n(5) {
		opts := genTestOptions(s)
		switch s.n(36) {
		case 0:
			v.Trim()
		case 1:
			v.Min(s.n(10), opts...)
		case 2:
			v.Max(s.n(10), opts...)
		case 3:
			v.Len(s.n(10), opts...)
		case 4:
			v.Email(opts...)
		case 5:
			v.URL(opts...)
		case 6:
			v.IP(opts...)
		case 7:
			v.IPv4(opts...)
		case 8:
			v.IPv6(opts...)
		case 9:
			v.MAC(opts...)
		case 10:
			v.UUID(opts...)
		case 11:
			v.Match(fuzzRegex, opts...)
		case 12:
			v.OneOf([]T{T(s.str()), T(s.str())}, opts...)
		case 13:
			v.HasPrefix(T(s.str()), opts...)
		case 14:
			v.HasSuffix(T(s.str()), opts...)
		case 15:
			v.Contains(T(s.str()), opts...)
		case 16:
			v.ContainsUpper(opts...)
		case 17:
			v.ContainsDigit(opts...)
		case 18:
			v.ContainsSpecial(opts...)
		case 19:
			v.Not().Len(s.n(10), opts...)
		case 20:
			v.Not().Email(opts...)
		case 21:
			v.Not().URL(opts...)
		case 22:
			v.Not().MAC(opts...)
		case 23:
			v.Not().UUID(opts...)
		case 24:
			v.Not().Match(fuzzRegex, opts...)
		case 25:
			v.Not().OneOf([]T{T(s.str())}, opts...)
		case 26:
			v.Not().HasPrefix(T(s.str()), opts...)
		case 27:
			v.Not().HasSuffix(T(s.str()), opts...)
		case 28:
			v.Not().Contains(T(s.str()), opts...)
		case 29:
			v.Not().ContainsUpper(opts...)
		case 30:
			v.Not().ContainsDigit(opts...)
		case 31:
			v.Not().ContainsSpecial(opts...)
		default:
			addPrimitiveModifier(s, v)
		}
	}
	return v
}

func genNumber[T z.Numeric](s *fuzzSrc, create func(...z.SchemaOption) *z.NumberSchema[T]) *z.NumberSchema[T] {
	v := create(genSchemaOptions[T](s)...)
	for range s.n(5) {
		x, opts := genValue[T](s), genTestOptions(s)
		switch s.n(12) {
		case 0:
			v.GT(x, opts...)
		case 1:
			v.GTE(x, opts...)
		case 2:
			v.LT(x, opts...)
		case 3:
			v.LTE(x, opts...)
		case 4:
			v.EQ(x, opts...)
		case 5:
			v.OneOf([]T{x}, opts...)
		case 6:
			v.Not().EQ(x, opts...)
		case 7:
			v.Not().OneOf([]T{x}, opts...)
		default:
			addPrimitiveModifier(s, v)
		}
	}
	return v
}

func genBool[T ~bool](s *fuzzSrc, create func(...z.SchemaOption) *z.BoolSchema[T]) *z.BoolSchema[T] {
	v := create(genSchemaOptions[T](s)...)
	for range s.n(4) {
		switch s.n(6) {
		case 0:
			v.True()
		case 1:
			v.False()
		case 2:
			v.EQ(T(s.bool()))
		default:
			addPrimitiveModifier(s, v)
		}
	}
	return v
}

func genTime(s *fuzzSrc) *z.TimeSchema {
	schemaOpts := genSchemaOptions[time.Time](s)
	switch s.n(4) {
	case 0:
		schemaOpts = append(schemaOpts, z.Time.Format(s.str()))
	case 1:
		at, err := genValue[time.Time](s), s.err()
		schemaOpts = append(schemaOpts, z.Time.FormatFunc(func(string) (time.Time, error) { return at, err }))
	}
	v := z.Time(schemaOpts...)
	for range s.n(4) {
		at, opts := genValue[time.Time](s), genTestOptions(s)
		switch s.n(6) {
		case 0:
			v.After(at, opts...)
		case 1:
			v.Before(at, opts...)
		case 2:
			v.EQ(at, opts...)
		default:
			addPrimitiveModifier(s, v)
		}
	}
	return v
}

func genAny(s *fuzzSrc) *z.AnySchema {
	v := z.EXPERIMENTAL_ANY()
	for range s.n(4) {
		addPrimitiveModifier(s, v)
	}
	return v
}

func genPreprocess(s *fuzzSrc) *z.PreprocessSchema[any, string] {
	out, err := s.str(), s.err()
	return z.Preprocess(func(any, z.Ctx) (string, error) { return out, err }, genString(s, z.String))
}

func genBoxed(s *fuzzSrc) *z.BoxedSchema[fuzzBox, string] {
	unboxErr, boxErr := s.err(), s.err()
	unbox := func(b fuzzBox, _ z.Ctx) (string, error) { return b.V, unboxErr }
	if s.bool() {
		return z.Boxed(genString(s, z.String), unbox, nil)
	}
	return z.Boxed(genString(s, z.String), unbox, func(v string, _ z.Ctx) (fuzzBox, error) { return fuzzBox{v}, boxErr })
}

func genSlice[T any](s *fuzzSrc, elem reflect.Type, schema z.SchemaFor[T]) *z.SliceSchema[T] {
	var schemaOpts []z.SchemaOption
	if s.n(4) == 0 {
		err := s.err()
		schemaOpts = append(schemaOpts, z.WithCoercer(func(data any) (any, error) { return []any{data}, err }))
	}
	v := z.Slice(schema, schemaOpts...)
	for range s.n(4) {
		opts := genTestOptions(s)
		switch s.n(10) {
		case 0:
			v.Min(s.n(4), opts...)
		case 1:
			v.Max(s.n(4), opts...)
		case 2:
			v.Len(s.n(4), opts...)
		case 3:
			v.Contains(genValue[T](s), opts...)
		case 4:
			v.Not().Len(s.n(4), opts...)
		case 5:
			v.Not().Contains(genValue[T](s), opts...)
		case 6:
			v.Required(opts...)
		case 7:
			v.Optional()
		default:
			if elem == reflect.TypeFor[T]() { // callbacks and defaults need the real type
				addContainerModifier(s, v)
			}
		}
	}
	return v
}

func genMap[K string | float64, V any](s *fuzzSrc, elem reflect.Type, key z.SchemaFor[K], value z.SchemaFor[V]) *z.MapSchema[K, V] {
	v := z.EXPERIMENTAL_MAP(key, value)
	for range s.n(4) {
		opts := genTestOptions(s)
		switch s.n(8) {
		case 0:
			v.Min(s.n(4), opts...)
		case 1:
			v.Max(s.n(4), opts...)
		case 2:
			v.Len(s.n(4), opts...)
		case 3:
			v.Required(opts...)
		case 4:
			v.Optional()
		default:
			if elem == reflect.TypeFor[V]() { // callbacks and defaults need the real type
				addContainerModifier(s, v)
			}
		}
	}
	return v
}

func genPtr[T any](s *fuzzSrc, schema z.SchemaFor[T]) *z.PointerSchema[T] {
	v := z.Ptr(schema)
	if s.bool() {
		v.NotNil(genTestOptions(s)...)
	}
	return v
}

func genDynamicStruct(s *fuzzSrc, depth int) (*z.DynamicStructSchema, reflect.Type) {
	shape := z.Shape{}
	var fields []reflect.StructField
	for _, name := range []string{"A", "B", "C"}[:1+s.n(3)] {
		n := genSchema(s, depth-1)
		shape[strings.ToLower(name)] = n.schema
		field := reflect.StructField{Name: name, Type: n.typ}
		if s.bool() {
			field.Tag = `zog:"tagged"`
		}
		fields = append(fields, field)
	}
	v := z.Struct(shape)
	for range s.n(3) {
		if s.bool() {
			v.Strict(genTestOptions(s)...)
		} else {
			addCallback(s, v, func(any) {})
		}
	}
	return v, reflect.StructOf(fields)
}

func genTypedStruct(s *fuzzSrc) *z.StructSchema[fuzzBox] {
	v := z.Struct(fuzzBoxShape{V: genString(s, z.String)})
	addStructModifiers(s, v)
	return v
}

func genRecursive(s *fuzzSrc) *z.StructSchema[fuzzTree] {
	return z.EXPERIMENTAL_RECURSIVE(func(self z.StructSelf[fuzzTree]) *z.StructSchema[fuzzTree] {
		v := z.Struct(fuzzTreeShape{V: genString(s, z.String), Next: genPtr(s, self()), Kids: z.Slice(self()).Max(s.n(4))})
		addStructModifiers(s, v)
		return v
	})
}

func addStructModifiers[T any](s *fuzzSrc, v *z.StructSchema[T]) {
	for range s.n(3) {
		if s.bool() {
			v.Strict(genTestOptions(s)...)
		} else {
			addCallback(s, v, genSetter[T](s))
		}
	}
}

// ! MODIFIERS SHARED BY SCHEMAS

type fuzzCallbacks[P, S any] interface {
	Test(t z.Test[P]) S
	TestFunc(fn z.BoolTFunc[P], opts ...z.TestOption) S
	Transform(fn z.Transform[P]) S
}

type fuzzContainer[T, S any] interface {
	fuzzCallbacks[*T, S]
	Required(opts ...z.TestOption) S
	Optional() S
	Default(v T) S
	DefaultFunc(fn func() T) S
}

type fuzzPrimitive[T, S any] interface {
	fuzzContainer[T, S]
	Catch(v T) S
	CatchFunc(fn func() T) S
}

func addPrimitiveModifier[T any, S fuzzPrimitive[T, S]](s *fuzzSrc, v S) {
	switch s.n(8) {
	case 0:
		v.Catch(genValue[T](s))
	case 1:
		v.CatchFunc(genFunc[T](s))
	default:
		addContainerModifier(s, v)
	}
}

func addContainerModifier[T any, S fuzzContainer[T, S]](s *fuzzSrc, v S) {
	switch s.n(7) {
	case 0:
		v.Required(genTestOptions(s)...)
	case 1:
		v.Optional()
	case 2:
		v.Default(genValue[T](s))
	case 3:
		v.DefaultFunc(genFunc[T](s))
	default:
		addCallback(s, v, genSetter[T](s))
	}
}

// addCallback adds a user defined test or transform. mutate is what a successful transform does to the value.
func addCallback[P any, S fuzzCallbacks[P, S]](s *fuzzSrc, v S, mutate func(P)) {
	switch s.n(4) {
	case 0:
		v.TestFunc(genBoolFunc[P](s), genTestOptions(s)...)
	case 1:
		v.Test(z.TestFunc(zconst.ZogIssueCode(s.str()), genBoolFunc[P](s), genTestOptions(s)...))
	case 2:
		msg, path := s.str(), genPath(s)
		v.Test(z.Test[P]{Func: func(val P, ctx z.Ctx) {
			ctx.AddIssue(ctx.Issue().SetMessage(msg).SetPath(path).SetValue(val))
		}})
	default:
		err := s.err()
		v.Transform(func(val P, ctx z.Ctx) error {
			if err == nil {
				mutate(val)
			}
			return err
		})
	}
}

func genSetter[T any](s *fuzzSrc) func(*T) {
	x := genFunc[T](s)
	return func(ptr *T) { *ptr = x() }
}

func genBoolFunc[P any](s *fuzzSrc) func(P, z.Ctx) bool {
	ok := s.bool()
	return func(_ P, ctx z.Ctx) bool {
		ctx.Get("key")
		return ok
	}
}

// ! OPTIONS

func genSchemaOptions[T any](s *fuzzSrc) []z.SchemaOption {
	if s.n(4) != 0 {
		return nil
	}
	x, err := genValue[T](s), s.err()
	return []z.SchemaOption{z.WithCoercer(func(any) (any, error) { return x, err })}
}

func genTestOptions(s *fuzzSrc) []z.TestOption {
	var opts []z.TestOption
	for range s.n(3) {
		switch s.n(5) {
		case 0:
			opts = append(opts, z.Message(s.str()))
		case 1:
			opts = append(opts, z.MessageFunc(formatFuzzIssue))
		case 2:
			opts = append(opts, z.IssueCode(zconst.ZogIssueCode(s.str())))
		case 3:
			opts = append(opts, z.IssuePath(genPath(s)))
		case 4:
			opts = append(opts, z.Params(map[string]any{s.str(): genInput(s, 1)}))
		}
	}
	return opts
}

func genExecOptions(s *fuzzSrc) []z.ExecOption {
	var opts []z.ExecOption
	if s.bool() {
		opts = append(opts, z.WithCtxValue("key", genInput(s, 1)))
	}
	if s.bool() {
		opts = append(opts, z.WithIssueFormatter(formatFuzzIssue))
	}
	return opts
}

func formatFuzzIssue(issue *z.ZogIssue, ctx z.Ctx) {
	issue.SetMessage(fmt.Sprint(issue.Code, issue.Path, issue.Params, issue.Value, ctx.Get("key")))
}

func genPath(s *fuzzSrc) []string {
	var path []string
	for range s.n(3) {
		path = append(path, []string{"a", "[0]", "[", "]", "", s.str()}[s.n(6)])
	}
	return path
}

// ! VALUES

var fuzzRegex = regexp.MustCompile(`^a+$`)

type (
	fuzzString string
	fuzzBool   bool
	fuzzFloat  float64
)

type fuzzBox struct{ V string }

type fuzzBoxShape struct {
	z.ZShapeFor[fuzzBox]
	V z.SchemaFor[string]
}

type fuzzTree struct {
	V    string
	Next *fuzzTree
	Kids []fuzzTree
}

type fuzzTreeShape struct {
	z.ZShapeFor[fuzzTree]
	V    z.SchemaFor[string]
	Next z.SchemaFor[*fuzzTree]
	Kids z.SchemaFor[[]fuzzTree]
}

type fuzzPrivate struct {
	A string
	b string
}

func genParseInput(s *fuzzSrc) any {
	data := genInput(s, 4)
	if m, ok := data.(map[string]any); ok && s.bool() {
		if b, err := json.Marshal(m); err == nil {
			if dp, issue := zjson.Decode(bytes.NewReader(b)); issue == nil {
				return dp
			}
		}
	}
	return data
}

// genInput builds loosely typed data: JSON-like values plus other Go values callers can pass to Parse.
func genInput(s *fuzzSrc, depth int) any {
	kinds := 30
	if depth == 0 {
		kinds = 14 // only the cases that don't recurse
	}
	switch s.n(kinds) {
	case 0:
		return nil
	case 1:
		return s.str()
	case 2:
		return s.bool()
	case 3:
		return int(s.int())
	case 4:
		return s.int()
	case 5:
		return uint64(s.int())
	case 6:
		return float32(s.float())
	case 7:
		return s.float()
	case 8:
		return time.Unix(s.int(), 0)
	case 9:
		return []byte(s.str())
	case 10:
		return (*string)(nil)
	case 11:
		return fuzzBox{s.str()}
	case 12:
		return &fuzzBox{s.str()}
	case 13:
		return (*fuzzBox)(nil)
	case 14:
		return map[any]any{[]any{nil, 1, true, s.str(), s.float()}[s.n(5)]: genInput(s, depth-1)}
	case 15:
		return map[float64]string{s.float(): s.str()}
	case 16:
		return map[string]string{"a": s.str()}
	case 17:
		return map[fuzzString]string{"a": s.str()}
	case 18:
		return map[string]fuzzString{"a": fuzzString(s.str())}
	case 19:
		return url.Values{"a": {s.str()}}
	case 20:
		return fuzzPrivate{A: s.str(), b: s.str()}
	case 21:
		return [2]any{genInput(s, depth-1), genInput(s, depth-1)}
	case 22, 23, 24:
		l := make([]any, s.n(4))
		for i := range l {
			l[i] = genInput(s, depth-1)
		}
		return l
	default:
		m := map[string]any{}
		for range s.n(4) {
			key := []string{"a", "b", "c", "V", "Next", "Kids", "tagged", s.str()}[s.n(8)]
			m[key] = genInput(s, depth-1)
		}
		return m
	}
}

func genValue[T any](s *fuzzSrc) T {
	var x T
	fillValue(s, reflect.ValueOf(&x).Elem(), 3)
	return x
}

// genFunc returns a function that builds the same value every time, without sharing pointers between calls.
// Sharing them could make a recursive value contain itself.
func genFunc[T any](s *fuzzSrc) func() T {
	n := min(16, len(s.b))
	b := s.b[:n]
	s.b = s.b[n:]
	return func() T { return genValue[T](&fuzzSrc{b}) }
}

// fillValue sets v to a random value of its own type.
func fillValue(s *fuzzSrc, v reflect.Value, depth int) {
	if depth == 0 || s.n(5) == 0 {
		return // keep the zero value
	}
	if v.Type() == reflect.TypeFor[time.Time]() {
		v.Set(reflect.ValueOf(time.Unix(s.int(), 0)))
		return
	}
	switch v.Kind() {
	case reflect.String:
		v.SetString(s.str())
	case reflect.Bool:
		v.SetBool(s.bool())
	case reflect.Int, reflect.Int8, reflect.Int32, reflect.Int64:
		v.SetInt(s.int())
	case reflect.Uint, reflect.Uint8:
		v.SetUint(uint64(s.int()))
	case reflect.Float32, reflect.Float64:
		v.SetFloat(s.float())
	case reflect.Interface:
		if x := genInput(s, 1); x != nil {
			v.Set(reflect.ValueOf(x))
		}
	case reflect.Pointer:
		v.Set(reflect.New(v.Type().Elem()))
		fillValue(s, v.Elem(), depth-1)
	case reflect.Slice:
		v.Set(reflect.MakeSlice(v.Type(), s.n(4), 4))
		for i := range v.Len() {
			fillValue(s, v.Index(i), depth-1)
		}
	case reflect.Map:
		v.Set(reflect.MakeMap(v.Type()))
		for range s.n(3) {
			key, elem := reflect.New(v.Type().Key()).Elem(), reflect.New(v.Type().Elem()).Elem()
			fillValue(s, key, depth-1)
			fillValue(s, elem, depth-1)
			v.SetMapIndex(key, elem)
		}
	case reflect.Struct:
		for i := range v.NumField() {
			fillValue(s, v.Field(i), depth-1)
		}
	default:
		panic("fillValue: unsupported kind " + v.Kind().String())
	}
}
