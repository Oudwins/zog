package codegen

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestListZogSchemaTypesInDir(t *testing.T) {
	schemas, err := ListZogSchemaTypesInDir("../..")
	if err != nil {
		t.Fatal(err)
	}

	want := []string{
		"AnySchema",
		"BoolSchema[T]",
		"BoxedSchema[B, T]",
		"CustomSchema",
		"Custom[T]",
		"DynamicStructSchema",
		"DynamicUnionSchema",
		"LazySchema[T]",
		"MapSchema[K, V]",
		"NumberSchema[T]",
		"PointerSchema[T]",
		"PreprocessSchema[F, T]",
		"SliceSchema[T]",
		"StringSchema[T]",
		"StructSchema[T]",
		"TimeSchema",
		"UnionSchema[T]",
		"boundSchema[T]",
		"lazySchema",
	}
	if !reflect.DeepEqual(schemas, want) {
		t.Fatalf("ListZogSchemaTypesInDir() = %v, want %v", schemas, want)
	}
}

func TestListZogSchemaTypesInDirChecksMethodSets(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/schemas\n\ngo 1.23\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	source := `package zog

type ZogSchema interface { schema(int) string }

type Valid struct{}
func (*Valid) schema(int) string { return "" }

type WrongSignature struct{}
func (*WrongSignature) schema(string) string { return "" }

type Promoted struct{ ZogSchema }
`
	if err := os.WriteFile(filepath.Join(dir, "schemas.go"), []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}

	stale := "package zog\n\nfunc (*Valid) stale() { missing() }\n"
	if err := os.WriteFile(filepath.Join(dir, "generated.go"), []byte(stale), 0o644); err != nil {
		t.Fatal(err)
	}

	schemas, err := ListZogSchemaTypesInDir(dir, "generated.go")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"Promoted", "Valid"}
	if !reflect.DeepEqual(schemas, want) {
		t.Fatalf("ListZogSchemaTypesInDir() = %v, want %v", schemas, want)
	}
}
