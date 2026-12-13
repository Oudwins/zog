package codegen

import (
	"fmt"
	"go/types"
	"path/filepath"
	"sort"
	"strings"

	"golang.org/x/tools/go/packages"
)

// ListZogSchemaTypesInDir returns the concrete schema receiver types declared in dir.
// Files in ignore are loaded as empty files, so a stale generated file cannot break the type check.
func ListZogSchemaTypesInDir(dir string, ignore ...string) ([]string, error) {
	overlay := map[string][]byte{}
	for _, name := range ignore {
		path, err := filepath.Abs(filepath.Join(dir, name))
		if err != nil {
			return nil, err
		}
		overlay[path] = []byte("package zog\n")
	}
	loaded, err := packages.Load(&packages.Config{Mode: packages.LoadSyntax, Dir: dir, Overlay: overlay}, ".")
	if err != nil {
		return nil, fmt.Errorf("load package: %w", err)
	}
	if len(loaded) != 1 || loaded[0].Name != "zog" {
		return nil, fmt.Errorf("package zog not found in %s", dir)
	}
	pkg := loaded[0]
	if len(pkg.Errors) > 0 {
		return nil, fmt.Errorf("load package: %s", pkg.Errors[0])
	}

	zogSchemaObject := pkg.Types.Scope().Lookup("ZogSchema")
	if zogSchemaObject == nil {
		return nil, fmt.Errorf("ZogSchema not found")
	}
	zogSchema, ok := zogSchemaObject.Type().Underlying().(*types.Interface)
	if !ok {
		return nil, fmt.Errorf("ZogSchema is not an interface")
	}

	var schemas []string
	for _, name := range pkg.Types.Scope().Names() {
		typeName, ok := pkg.Types.Scope().Lookup(name).(*types.TypeName)
		if !ok || typeName.IsAlias() {
			continue
		}
		named, ok := typeName.Type().(*types.Named)
		if !ok {
			continue
		}
		if _, ok := named.Underlying().(*types.Struct); !ok || !types.Implements(types.NewPointer(named), zogSchema) {
			continue
		}
		if named.TypeParams().Len() > 0 {
			var typeParams []string
			for i := range named.TypeParams().Len() {
				typeParams = append(typeParams, named.TypeParams().At(i).Obj().Name())
			}
			name += "[" + strings.Join(typeParams, ", ") + "]"
		}
		schemas = append(schemas, name)
	}
	sort.Strings(schemas)
	return schemas, nil
}
