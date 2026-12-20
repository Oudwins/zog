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

func TestSSGUsage(t *testing.T) {
	t.Setenv("GOFILE", "")
	for _, args := range [][]string{nil, {"other"}, {"ssg"}, {"ssg", "-bad"}, {"ssg", "-output", "../x.go", "-type", "User"}} {
		require.Error(t, run(args, io.Discard))
	}
	require.NoError(t, run([]string{"ssg", "-h"}, io.Discard))
	for _, file := range []string{"_shapes.go", ".shapes.go"} {
		require.ErrorContains(t, run([]string{"ssg", "-type", "User", "-output", file}, io.Discard), "-output")
	}
}

func TestSSGDirectiveSelection(t *testing.T) {
	file := filepath.Join(t.TempDir(), "models.go")
	require.NoError(t, os.WriteFile(file, []byte(`package models
`+directive+`go run github.com/Oudwins/zog/cmd/zog@latest ssg
type User struct{}
`+directive+`zog ssg -type Address,City
`+directive+`go tool zog ssg -type Other -output other.go
`+directive+`zog ssg -from ../models -type Remote
`+directive+`echo zog ssg -type Ignored
`), 0644))
	for _, tc := range []struct {
		line string
		opts options
		want []string
	}{
		{"2", options{from: "."}, []string{"User", "Address", "City"}},
		{"4", options{from: ".", names: "Address,City"}, []string{"User", "Address", "City"}},
		{"5", options{from: ".", names: "Other", output: "other.go"}, []string{"Other"}},
		{"6", options{from: "../models", names: "Remote"}, []string{"Remote"}},
	} {
		names, err := tc.opts.selectedTypes(file, tc.line)
		require.NoError(t, err)
		require.Equal(t, tc.want, names)
	}
}

func TestSSGInterfaceFields(t *testing.T) {
	dst := types.NewPackage("example.com/dst", "dst").Scope()
	require.NoError(t, checkFieldType("interface{ seal() }", nil))
	require.NoError(t, checkFieldType("interface{ model.Sealed; Open() }", dst))
	require.Error(t, checkFieldType("interface{ seal() }", dst))
	require.Error(t, checkFieldType("[]map[string]interface{ seal() }", dst))
}

func TestSSGShadowedTypes(t *testing.T) {
	dst := types.NewPackage("example.com/dst", "dst")
	dst.Scope().Insert(types.NewTypeName(0, dst, "string", types.Typ[types.Int]))
	require.ErrorContains(t, checkFieldType("[]map[string]*model.User", dst.Scope()), "shadows predeclared type string")
	require.NoError(t, checkFieldType("func(string int) model.User", dst.Scope()))
	require.NoError(t, checkFieldType("string", nil))
}

func TestSSGConsumer(t *testing.T) {
	root, err := filepath.Abs("../..")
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
	write("left/item.go", "package model\ntype Item struct{ ID int }")
	write("right/item.go", "package model\ntype Item struct{ ID int; Details struct{ Label string } }")
	write("place/id.go", "package UserAddress\ntype Code string")
	write("clash/group.go", "package UserShape\ntype First struct{}\ntype User struct{ ID int }")
	write("items/item.go", "package string\ntype Item struct{ ID int }")
	write("models/user.go", `package models
import (
 l "example.com/app/left"
 r "example.com/app/right"
 items "example.com/app/items"
 place "example.com/app/place"
)
type MyID string
`+directive+`go run github.com/Oudwins/zog/cmd/zog ssg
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
`+directive+`go run github.com/Oudwins/zog/cmd/zog ssg
type Profile struct{ Handle string }
type Unselected struct{}
`)
	write("main.go", `package app
import (
 z "github.com/Oudwins/zog"
 "example.com/app/models"
 "example.com/app/right"
)
`+directive+`go run github.com/Oudwins/zog/cmd/zog ssg -from ./right -type Item
`+directive+`go run github.com/Oudwins/zog/cmd/zog ssg -from ./clash -type First,User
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
	out := runGo(true, "run", "github.com/Oudwins/zog/cmd/zog", "ssg", "-from", "./models", "-type", "User", "-output", "private.go")
	require.Contains(t, out, "User.Address")
	require.Contains(t, out, "unexported")
	require.NoFileExists(t, filepath.Join(dir, "private.go"))
	write("shadow.go", "package app\ntype string int")
	out = runGo(true, "run", "github.com/Oudwins/zog/cmd/zog", "ssg", "-from", "./right", "-type", "Item")
	require.Contains(t, out, "ItemDetails.Label")
	require.Contains(t, out, "shadows predeclared type string")
	require.NoFileExists(t, filepath.Join(dir, "item_zog_shapes_gen.go"))
	require.NoError(t, os.Remove(filepath.Join(dir, "shadow.go")))
	write("reserved.go", "package app\ntype Reserved struct{ ZShapeFor string }")
	out = runGo(true, "run", "github.com/Oudwins/zog/cmd/zog", "ssg", "-type", "Reserved")
	require.Contains(t, out, "Reserved.ZShapeFor: field name conflicts with the embedded shape marker")
	runGo(false, "generate", "./...")
	write("platform_"+runtime.GOOS+".go", "package app\ntype Platform struct{}")
	write("tagged.go", "//go:build !never\n\npackage app\ntype Tagged struct{}")
	for name, file := range map[string]string{"Platform": "platform_" + runtime.GOOS, "Tagged": "tagged"} {
		out := runGo(true, "run", "github.com/Oudwins/zog/cmd/zog", "ssg", "-type", name)
		require.Contains(t, out, "build constraints")
		require.NoFileExists(t, filepath.Join(dir, file+"_zog_shapes_gen.go"))
	}
	runGo(false, "test", "./...")
	group, err := os.ReadFile(filepath.Join(dir, "group_zog_shapes_gen.go"))
	require.NoError(t, err)
	require.Contains(t, string(group), "type FirstShape struct")
	require.Contains(t, string(group), "type UserShape struct")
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
	require.Contains(t, runGo(true, "generate", "./models"), "UserAddressStopsShape")
	require.NoError(t, os.Remove(filepath.Join(dir, "models/conflict.go")))
	write("right/extra.go", "package model\ntype Extra struct{ Label string; hidden int }")
	runGo(false, "run", "github.com/Oudwins/zog/cmd/zog", "ssg", "-from", "./right", "-type", "Item,Extra")
	items, err := os.ReadFile(filepath.Join(dir, "item_zog_shapes_gen.go"))
	require.NoError(t, err)
	require.Contains(t, string(items), "type ItemDetailsShape struct")
	require.NotContains(t, string(items), "ExtraShape")
	expanded, err := os.ReadFile(filepath.Join(dir, "extra_zog_shapes_gen.go"))
	require.NoError(t, err)
	require.Contains(t, string(expanded), "type ExtraShape struct")
	runGo(false, "test", ".")
	write("right/item.go", "package model\ntype Item struct{ ID int; Details struct{ Label string }; Price int }")
	require.Contains(t, runGo(true, "test", "."), "item_zog_shapes_gen.go")
	runGo(false, "generate", ".")
	runGo(false, "test", ".")
	require.Contains(t, runGo(true, "run", "github.com/Oudwins/zog/cmd/zog", "ssg", "-from", "./left", "-type", "Item"), "refusing to overwrite")
	write("combined.go", "package app\ntype One struct{}")
	write("separate.go", "package app\ntype Two struct{}")
	runGo(false, "run", "github.com/Oudwins/zog/cmd/zog", "ssg", "-type", "One,Two", "-output", "custom.go")
	custom, err := os.ReadFile(filepath.Join(dir, "custom.go"))
	require.NoError(t, err)
	require.Contains(t, string(custom), "type OneShape struct")
	require.Contains(t, string(custom), "type TwoShape struct")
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
	added = strings.Replace(added, "//go:generate go run github.com/Oudwins/zog/cmd/zog ssg\ntype Profile", "type Profile", 1)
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
	write("item_zog_shapes_gen.go", "package app\n// handwritten\n")
	require.Contains(t, runGo(true, "generate", "."), "refusing to overwrite")
}
