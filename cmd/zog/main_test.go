package main

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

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

func TestSSGInterfaceFields(t *testing.T) {
	require.True(t, accessibleType("interface{ seal() }", false))
	require.True(t, accessibleType("interface{ model.Sealed; Open() }", true))
	require.False(t, accessibleType("interface{ seal() }", true))
	require.False(t, accessibleType("[]map[string]interface{ seal() }", true))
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
	write("right/item.go", "package model\ntype Item struct{ ID int }")
	write("clash/item.go", "package UserShape\ntype First struct{}\ntype User struct{ ID int }")
	write("items/item.go", "package string\ntype Item struct{ ID int }")
	write("models/user.go", `package models
import (
 l "example.com/app/left"
 r "example.com/app/right"
 items "example.com/app/items"
)
//go:generate go run github.com/Oudwins/zog/cmd/zog ssg
// User is a user.
type User struct {
 Name, Email string
 Left l.Item
 Right []*r.Item
 Item items.Item
 Manager *User
 hidden int
}
`)
	write("main.go", `package app
import (
 z "github.com/Oudwins/zog"
 "example.com/app/models"
 "example.com/app/right"
)
//go:generate go run github.com/Oudwins/zog/cmd/zog ssg -from ./right -type Item
//go:generate go run github.com/Oudwins/zog/cmd/zog ssg -from ./clash -type First,User
var item = z.Struct(ItemShape{ID:z.Int()})
var user = z.EXPERIMENTAL_RECURSIVE(func(self z.StructSelf[models.User]) *z.StructSchema[models.User] {
 return z.Struct(models.UserShape{Name:z.String(), Right:z.Slice(z.Ptr(item)), Manager:z.Ptr(self())}).Strict()
})
var _ *z.StructSchema[models.User] = user
var _ *z.StructSchema[model.Item] = item
`)
	runGo(false, "generate", "./...")
	write("platform_"+runtime.GOOS+".go", "package app\ntype Platform struct{}")
	write("tagged.go", "//go:build !never\n\npackage app\ntype Tagged struct{}")
	for _, name := range []string{"Platform", "Tagged"} {
		out := runGo(true, "run", "github.com/Oudwins/zog/cmd/zog", "ssg", "-type", name)
		require.Contains(t, out, "build constraints")
		require.NoFileExists(t, filepath.Join(dir, "zog_"+name+"_gen.go"))
	}
	runGo(false, "test", "./...")
	file := filepath.Join(dir, "models/zog_User_gen.go")
	before, err := os.ReadFile(file)
	require.NoError(t, err)
	require.NotContains(t, string(before), "hidden")
	runGo(false, "generate", "./...")
	after, err := os.ReadFile(file)
	require.NoError(t, err)
	require.Equal(t, before, after)
	write("right/extra.go", "package model\ntype Extra struct{ Label string }")
	runGo(false, "run", "github.com/Oudwins/zog/cmd/zog", "ssg", "-from", "./right", "-type", "Item,Extra")
	expanded, err := os.ReadFile(filepath.Join(dir, "zog_Item_gen.go"))
	require.NoError(t, err)
	require.Contains(t, string(expanded), "type ExtraShape struct")
	require.Contains(t, runGo(true, "run", "github.com/Oudwins/zog/cmd/zog", "ssg", "-from", "./left", "-type", "Item"), "refusing to overwrite")
	write("bad.go", `package app
import (
 z "github.com/Oudwins/zog"
 "example.com/app/models"
)
var _ = models.UserShape{Nmae:z.String()}
var _ = models.UserShape{Name:z.Int()}
var _ = models.UserShape{Right:z.Slice(item)}
var _ = user.Validate(new(int))
var _ = user.Parse(nil,new(int))
var _ = z.EXPERIMENTAL_UNION(user, item)
var _ = z.EXPERIMENTAL_RECURSIVE(func(self z.StructSelf[models.User]) *z.StructSchema[models.User] {
 _ = self(func(s *z.UnionSchema[models.User]) *z.UnionSchema[models.User] { return s })
 return user
})
`)
	errors := runGo(true, "test", ".")
	for _, phrase := range []string{"Nmae", "z.Int()", "z.Slice(item)", "user.Validate", "user.Parse", "EXPERIMENTAL_UNION", "argument to self"} {
		require.Contains(t, errors, phrase)
	}
	require.NoError(t, os.Remove(filepath.Join(dir, "bad.go")))
	source, err := os.ReadFile(filepath.Join(dir, "models/user.go"))
	require.NoError(t, err)
	write("models/user.go", strings.Replace(string(source), "Name, Email", "DisplayName, Email", 1))
	require.Contains(t, runGo(true, "test", "./models"), "model.Name")
	runGo(false, "generate", "./models")
	require.Contains(t, runGo(true, "test", "."), "unknown field Name")
	write("zog_Item_gen.go", "package app\n// handwritten\n")
	require.Contains(t, runGo(true, "generate", "."), "refusing to overwrite")
}
