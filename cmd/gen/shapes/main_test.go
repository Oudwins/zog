package main

import (
	"go/types"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// Keep fixture directives out of go generate's line-based scan of this file.
const directive = "//go:generate "

func TestShapesUsage(t *testing.T) {
	t.Setenv("GOFILE", "")
	for _, args := range [][]string{{"other"}, {"-bad"}, {"-type", "User"}} {
		require.Error(t, run(args, io.Discard))
	}
	require.ErrorContains(t, run(nil, io.Discard), "run go generate")
	require.NoError(t, run([]string{"-h"}, io.Discard))
}

func TestShapesDirectiveSelection(t *testing.T) {
	file := filepath.Join(t.TempDir(), "models.go")
	write := func(content string) {
		require.NoError(t, os.WriteFile(file, []byte("package models\n"+content), 0644))
	}
	for _, command := range []string{
		"shapes",
		"go tool shapes -dir ../schemas",
		`go run github.com/Oudwins/zog/cmd/gen/shapes@latest -dir "../schemas"`,
		"go run -mod=mod github.com/Oudwins/zog/cmd/gen/shapes",
	} {
		write(directive + command + "\ntype User struct{}\n" +
			directive + "stringer -type shapes\ntype Unselected struct{}\n" +
			directive + command + "\n// Address has a comment.\ntype Address struct{}\n")
		for _, line := range []string{"2", "6"} {
			names, err := selectedStructs(file, line)
			require.NoError(t, err)
			require.Equal(t, []string{"User", "Address"}, names)
		}
		_, err := selectedStructs(file, "3")
		require.ErrorContains(t, err, "missing //go:generate directive")
	}
	for _, other := range []string{
		"shapes -dir ../schemas",
		"go tool shapes -dir ../schemas",
		"go run -mod=mod github.com/Oudwins/zog/cmd/gen/shapes@latest",
	} {
		write(directive + "shapes\ntype User struct{}\n" + directive + other + "\ntype Address struct{}\n")
		for _, line := range []string{"2", "4"} {
			_, err := selectedStructs(file, line)
			require.ErrorContains(t, err, "must be identical")
		}
	}
	for _, command := range []string{"./generate.sh", "-command shapes go run github.com/Oudwins/zog/cmd/gen/shapes", "stringer -type shapes"} {
		write(directive + command + "\ntype User struct{}\n")
		_, err := selectedStructs(file, "2")
		require.ErrorContains(t, err, "call the generator directly")
	}
	for _, content := range []string{"func f() {}\ntype User struct{}\n", "type (\n User struct{}\n Address struct{}\n)\n", ""} {
		write(directive + "shapes\n" + content)
		_, err := selectedStructs(file, "2")
		require.ErrorContains(t, err, "expected a struct declared on its own")
	}
}

func TestShapesInterfaceFields(t *testing.T) {
	dst := types.NewPackage("example.com/dst", "dst").Scope()
	require.NoError(t, checkFieldType("interface{ seal() }", nil))
	require.NoError(t, checkFieldType("interface{ model.Sealed; Open() }", dst))
	require.Error(t, checkFieldType("interface{ seal() }", dst))
	require.Error(t, checkFieldType("[]map[string]interface{ seal() }", dst))
}

func TestShapesShadowedTypes(t *testing.T) {
	dst := types.NewPackage("example.com/dst", "dst")
	dst.Scope().Insert(types.NewTypeName(0, dst, "string", types.Typ[types.Int]))
	require.ErrorContains(t, checkFieldType("[]map[string]*model.User", dst.Scope()), "shadows predeclared type string")
	require.NoError(t, checkFieldType("func(string int) model.User", dst.Scope()))
	require.NoError(t, checkFieldType("string", nil))
}

func TestShapesConsumer(t *testing.T) {
	root, err := filepath.Abs("../../..")
	require.NoError(t, err)
	dir := t.TempDir()
	write := func(name, content string) {
		t.Helper()
		path := filepath.Join(dir, name)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0755))
		require.NoError(t, os.WriteFile(path, []byte(content), 0644))
	}
	runGo := func(wantError bool, args ...string) string {
		t.Helper()
		cmd := exec.Command("go", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=-mod=mod")
		out, err := cmd.CombinedOutput()
		if wantError {
			require.Error(t, err, string(out))
		} else {
			require.NoError(t, err, string(out))
		}
		return string(out)
	}
	write("go.mod", "module example.com/app\n\ngo 1.23.0\n\nrequire github.com/Oudwins/zog v0.0.0\nreplace github.com/Oudwins/zog => "+filepath.ToSlash(root)+"\n")
	const toRoot = directive + "go run github.com/Oudwins/zog/cmd/gen/shapes -dir ..\n"
	write("left/item.go", "package model\ntype Item struct{ ID int }")
	write("right/item.go", "package model\n"+toRoot+"type Item struct{ ID int; Details struct{ Label string } }")
	write("place/id.go", "package UserAddress\ntype Code string")
	write("clash/group.go", "package UserShape\n"+toRoot+"type First struct{}\n"+toRoot+"type User struct{ ID int }")
	write("items/item.go", "package string\ntype Item struct{ ID int }")
	write("models/user.go", `package models
import (
 l "example.com/app/left"
 r "example.com/app/right"
 items "example.com/app/items"
 place "example.com/app/place"
)
type MyID string
`+directive+`go run github.com/Oudwins/zog/cmd/gen/shapes
// User is a user.
type User struct {
 Name, Email string
 For string
 Left l.Item
 Right []*r.Item
 Item items.Item
 Manager *User
 ID MyID
 History map[string][2]struct { Date string }
 Address struct {
  ID int "zog:\"id\""
  name string
  Stops []*struct { Code place.Code }
 }
 hidden int
}
`+directive+`go run github.com/Oudwins/zog/cmd/gen/shapes
type Profile struct{ Handle string }
type Unselected struct{}
`)
	write("main.go", `package app
import (
 z "github.com/Oudwins/zog"
 "example.com/app/models"
 "example.com/app/right"
)
var item = z.Struct(ItemShape{ID:z.Int(), Details:z.Struct(ItemDetailsShape{Label:z.String()})})
var user = z.EXPERIMENTAL_RECURSIVE(func(self z.StructSelf[models.User]) *z.StructSchema[models.User] {
 return z.Struct(models.UserShape{Name:z.String(), Right:z.Slice(z.Ptr(item)), Manager:z.Ptr(self())}).Strict()
})
var _ *z.StructSchema[models.User] = user
var _ *z.StructSchema[model.Item] = item
var _ z.SchemaFor[map[string][2]models.UserHistory] = models.UserShape{}.History
`)
	write("models/inline_test.go", `package models
import (
 "testing"
 z "github.com/Oudwins/zog"
)
func TestInline(t *testing.T) {
 address := z.Struct(UserAddressShape{ID:z.Int().GT(0), Stops:z.Slice(z.Ptr(z.Struct(UserAddressStopsShape{})))})
 schema := z.Struct(UserShape{ID:z.StringLike[MyID](), For:z.String().Required(), Address:address})
 var u User
 u.Address.name = "private"
 if issues := schema.Parse(map[string]any{"ID":"abc", "For":"Ada", "Address":map[string]any{"id":"42"}}, &u); len(issues)!=0 {
  t.Fatal(issues)
 }
 if u.ID!="abc" || u.For!="Ada" || u.Address.ID!=42 || u.Address.name!="private" { t.Fatal(u) }
 if issues := address.Validate(&u.Address); len(issues)!=0 { t.Fatal(issues) }
 u.Address.ID = -1
 if issues := schema.Validate(&u); len(issues)!=1 { t.Fatal(issues) }
}
`)
	remove := func(name string) {
		t.Helper()
		require.NoError(t, os.Remove(filepath.Join(dir, name)))
	}
	const local = directive + "go run github.com/Oudwins/zog/cmd/gen/shapes\n"
	write("private/user.go", "package private\n"+toRoot+"type Private struct{ Address struct{ name string } }")
	out := runGo(true, "generate", "./private")
	require.Contains(t, out, "Private.Address")
	require.Contains(t, out, "unexported")
	require.NoFileExists(t, filepath.Join(dir, "user_private_zog_shapes_gen.go"))
	remove("private/user.go")
	write("shadow.go", "package app\ntype string int")
	out = runGo(true, "generate", "./right")
	require.Contains(t, out, "ItemDetails.Label")
	require.Contains(t, out, "shadows predeclared type string")
	require.NoFileExists(t, filepath.Join(dir, "item_model_zog_shapes_gen.go"))
	remove("shadow.go")
	write("empty/note.txt", "")
	write("reserved.go", "package app\n"+strings.TrimSpace(local)+" -dir empty\ntype Reserved struct{}")
	require.Contains(t, runGo(true, "generate", "."), "-dir must contain a Go package")
	write("reserved.go", "package app\n"+local+"type Reserved struct{ ZShapeFor string }")
	require.Contains(t, runGo(true, "generate", "."), "Reserved.ZShapeFor: field name conflicts with the embedded shape marker")
	remove("reserved.go")
	runGo(false, "generate", "./...")
	for file, content := range map[string]string{
		"platform_" + runtime.GOOS: "package app\n" + local + "type Platform struct{}",
		"tagged":                   "//go:build !never\n\npackage app\n" + local + "type Tagged struct{}",
	} {
		write(file+".go", content)
		require.Contains(t, runGo(true, "generate", "."), "build constraints")
		require.NoFileExists(t, filepath.Join(dir, file+"_zog_shapes_gen.go"))
		remove(file + ".go")
	}
	runGo(false, "test", "./...")
	group, err := os.ReadFile(filepath.Join(dir, "group_UserShape_zog_shapes_gen.go"))
	require.NoError(t, err)
	require.Contains(t, string(group), "type FirstShape struct")
	require.Contains(t, string(group), "type UserShape struct")
	write("clash/group.go", "package clash\n"+toRoot+"type First struct{}\n"+toRoot+"type User struct{ ID int }")
	runGo(false, "generate", "./clash")
	require.FileExists(t, filepath.Join(dir, "group_clash_zog_shapes_gen.go"))
	require.NoFileExists(t, filepath.Join(dir, "group_UserShape_zog_shapes_gen.go"))
	// The old output of group.go can have the name that group_api.go needs next.
	write("clash/group.go", "package api_clash\n"+toRoot+"type First struct{}\n"+toRoot+"type User struct{ ID int }")
	runGo(false, "generate", "./clash")
	write("clash/group.go", "package clash\n"+toRoot+"type First struct{}\n"+toRoot+"type User struct{ ID int }")
	write("clash/group_api.go", "package clash\n"+toRoot+"type API struct{}")
	require.Contains(t, runGo(true, "generate", "clash/group_api.go"), "refusing to overwrite")
	runGo(false, "generate", "./clash")
	runGo(false, "test", ".")
	file := filepath.Join(dir, "models/user_zog_shapes_gen.go")
	before, err := os.ReadFile(file)
	require.NoError(t, err)
	shape, _, _ := strings.Cut(string(before), "\n}")
	require.NotContains(t, shape, "hidden")
	require.Contains(t, string(before), "type UserShape struct")
	require.Contains(t, string(before), "type ProfileShape struct")
	require.NotContains(t, string(before), "UnselectedShape")
	require.Contains(t, string(before), "type UserAddress = struct")
	require.Contains(t, string(before), "type UserAddressStops = struct")
	runGo(false, "generate", "./...")
	after, err := os.ReadFile(file)
	require.NoError(t, err)
	require.Equal(t, before, after)
	write("models/conflict.go", "package models\ntype UserAddressStopsShape int")
	require.Contains(t, runGo(true, "generate", "./models"), "UserAddressStopsShape is already declared in conflict.go")
	remove("models/conflict.go")
	write("right/extra.go", "package model\n"+toRoot+"type Extra struct{ Label string; hidden int }")
	runGo(false, "generate", "./right")
	items, err := os.ReadFile(filepath.Join(dir, "item_model_zog_shapes_gen.go"))
	require.NoError(t, err)
	require.Contains(t, string(items), "type ItemDetailsShape struct")
	require.NotContains(t, string(items), "ExtraShape")
	expanded, err := os.ReadFile(filepath.Join(dir, "extra_model_zog_shapes_gen.go"))
	require.NoError(t, err)
	require.Contains(t, string(expanded), "type ExtraShape struct")
	runGo(false, "test", ".")
	write("right/item.go", "package model\n"+toRoot+"type Item struct{ ID int; Details struct{ Label string }; Price int }")
	require.Contains(t, runGo(true, "test", "."), "item_model_zog_shapes_gen.go")
	runGo(false, "generate", "./right")
	runGo(false, "test", ".")
	// Another package with the same name and file name must not replace the output.
	write("left/item.go", "package model\n"+toRoot+"type Item struct{ ID int }")
	require.Contains(t, runGo(true, "generate", "./left"), "refusing to overwrite")
	// Files sharing a destination keep separate outputs, and a bare name is a directory.
	write("plain/doc.go", "package plain")
	toPlain := strings.TrimSpace(local) + " -dir plain\n"
	write("one.go", "package app\n"+toPlain+"type One struct{}")
	write("two.go", "package app\n"+toPlain+"type Two struct{}")
	runGo(false, "generate", ".")
	require.FileExists(t, filepath.Join(dir, "plain/one_app_zog_shapes_gen.go"))
	require.FileExists(t, filepath.Join(dir, "plain/two_app_zog_shapes_gen.go"))
	runGo(false, "test", "./plain")
	// Renaming a source file replaces its output but keeps files we don't own.
	write("plain/gone_app_zog_shapes_gen.go", "package plain\n// handwritten\n")
	require.NoError(t, os.Rename(filepath.Join(dir, "two.go"), filepath.Join(dir, "renamed.go")))
	runGo(false, "generate", "one.go")
	require.FileExists(t, filepath.Join(dir, "plain/two_app_zog_shapes_gen.go"), "TwoShape has no replacement yet")
	runGo(false, "generate", ".")
	require.NoFileExists(t, filepath.Join(dir, "plain/two_app_zog_shapes_gen.go"))
	require.FileExists(t, filepath.Join(dir, "plain/renamed_app_zog_shapes_gen.go"))
	require.FileExists(t, filepath.Join(dir, "plain/one_app_zog_shapes_gen.go"))
	require.FileExists(t, filepath.Join(dir, "plain/gone_app_zog_shapes_gen.go"))
	runGo(false, "test", "./plain")
	// one.go runs first, while Two is still in the output of renamed.go.
	write("one.go", "package app\n"+toPlain+"type One struct{}\n"+toPlain+"type Two struct{ Inline struct{ ID int } }")
	write("renamed.go", "package app\n"+toPlain+"type Three struct{ More struct{ ID int } }\n"+toPlain+"type ThreeMoreInfo struct{}")
	runGo(false, "generate", ".")
	runGo(false, "test", "./plain")
	write("one.go", "package app\n"+toPlain+"type One struct{}\n"+toPlain+"type Two struct{ Inline struct{ ID int } }\n"+toPlain+"type ThreeMoreInfo struct{}")
	write("renamed.go", "package app\n"+toPlain+"type Three struct{ More struct{ ID int } }")
	runGo(false, "generate", ".")
	runGo(false, "test", "./plain")
	// Without shapes directives left, the output goes away on the next run.
	write("renamed.go", "package app\n"+directive+"go version\ntype Three struct{}")
	runGo(false, "generate", ".")
	require.NoFileExists(t, filepath.Join(dir, "plain/renamed_app_zog_shapes_gen.go"))
	runGo(false, "test", "./plain")
	// Two structs that need the same generated name still conflict.
	write("renamed.go", "package app\n"+toPlain+"type TwoInline struct{}")
	require.Contains(t, runGo(true, "generate", "."), "TwoInlineShape is already declared in one_app_zog_shapes_gen.go")
	remove("renamed.go")
	write("bad.go", `package app
import (
 z "github.com/Oudwins/zog"
 "example.com/app/models"
 "github.com/Oudwins/zog/zhttp"
)
var _ = models.UserShape{Nmae:z.String()}
var _ = models.UserShape{Name:z.Int()}
var _ = models.UserShape{Right:z.Slice(item)}
var _ = user.Validate(new(int))
var _ = user.Parse(nil,new(int))
var _ = z.EXPERIMENTAL_UNION([]z.SchemaFor[models.User]{user, item})
var _ = z.Group(user, item)
var _ = z.EXPERIMENTAL_RECURSIVE(func(self z.StructSelf[models.User]) *z.StructSchema[models.User] {
 _ = self(func(s *z.UnionSchema[models.User]) *z.UnionSchema[models.User] { return s })
 return user
})
var _ = user.TestFunc(func(*models.MyID, z.Ctx) bool { return true })
var _ = z.Slice(user).Transform(func(*[]int, z.Ctx) error { return nil })
var _ = z.EXPERIMENTAL_MAP(z.String(), user).Test(z.Test[*map[string]int]{})
var users = z.Slice(user)
var scores = z.EXPERIMENTAL_MAP(z.String(), user)
var _ = users.Parse(nil, new([]int))
var _ = users.Validate(new([]int))
var _ = z.Slice(user).Default([]int{1})
var _ = users.DefaultFunc(func() []int { return nil })
var _ = users.Contains(1)
var _ = z.Ptr(user).Parse(nil, new(*int))
var _ = z.Ptr(user).Validate(new(int))
var _ = scores.Parse(nil, new(map[string]int))
var _ = zhttp.HttpParser(user).Parse(nil, new(int))
var _ = z.Bind[int](user)
var _ = z.ToZSS[int](user)
func identity(v int, _ z.Ctx) (int, error) { return v, nil }
var _ = z.EXPERIMENTAL_MAP[string,int](z.String(), user)
var _ = z.Preprocess(identity, user)
var _ = z.Boxed(user, identity, identity)
`)
	// Report every mismatch, including those beyond Go's default error limit.
	errors := runGo(true, "test", "-gcflags=-e", ".")
	for _, phrase := range []string{
		"Nmae", "z.Int()", "z.Slice(item)", "user.Validate", "user.Parse", "cannot use item ", "in call to z.Group", "argument to self",
		"users.Parse", "users.Validate", "z.Slice(user).Default", "users.DefaultFunc", "users.Contains",
		"z.Ptr(user).Parse", "z.Ptr(user).Validate", "scores.Parse", "HttpParser(user).Parse", "z.Bind[int]", "z.ToZSS[int]",
		"z.EXPERIMENTAL_MAP[string, int]", "z.Preprocess", "z.Boxed",
		"user.TestFunc", "z.Slice(user).Transform", "z.EXPERIMENTAL_MAP(z.String(), user).Test",
	} {
		require.Contains(t, errors, phrase)
	}
	require.NoError(t, os.Remove(filepath.Join(dir, "bad.go")))
	source, err := os.ReadFile(filepath.Join(dir, "models/user.go"))
	require.NoError(t, err)
	added := strings.Replace(string(source), "Name, Email", "Name, Email, Phone", 1)
	added = strings.Replace(added, "//go:generate go run github.com/Oudwins/zog/cmd/gen/shapes\ntype Profile", "type Profile", 1)
	write("models/user.go", added)
	require.Contains(t, runGo(true, "test", "./models"), "user_zog_shapes_gen.go")
	runGo(false, "generate", "./models")
	runGo(false, "test", "./models")
	updated, err := os.ReadFile(file)
	require.NoError(t, err)
	require.NotContains(t, string(updated), "ProfileShape")
	write("models/user.go", strings.Replace(added, "Name, Email", "DisplayName, Email", 1))
	require.Contains(t, runGo(true, "test", "./models"), "user_zog_shapes_gen.go")
	runGo(false, "generate", "./models")
	require.Contains(t, runGo(true, "test", "."), "unknown field Name")
	write("item_model_zog_shapes_gen.go", "package app\n// handwritten\n")
	require.Contains(t, runGo(true, "generate", "./right"), "refusing to overwrite")
}
