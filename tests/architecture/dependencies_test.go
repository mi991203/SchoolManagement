package architecture

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// Guard the requested service layers against dependencies flowing back upward.
func TestLayerDependencies(t *testing.T) {
	const module = "github.com/mi991203/SchoolManagement/"
	allowed := map[string][]string{
		"api":        {"backend/logic", "backend/pb/"},
		"conf":       {},
		"logic":      {"backend/dao", "backend/model", "backend/serializer", "backend/internal/", "backend/thirdparty/", "backend/pb/"},
		"dao":        {"backend/model", "deploy/database/migrations"},
		"model":      {},
		"serializer": {"backend/pb/", "libs/go/transport"},
	}
	for layer, dependencies := range allowed {
		err := filepath.WalkDir(filepath.Join("..", "..", "backend", layer), func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			f, e := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
			if e != nil {
				return e
			}
			for _, i := range f.Imports {
				name, e := strconv.Unquote(i.Path.Value)
				if e != nil {
					return e
				}
				if !strings.HasPrefix(name, module) {
					if layer == "logic" && (strings.HasPrefix(name, "gorm.io/") || strings.Contains(name, "go-sql-driver")) {
						t.Errorf("%s imports persistence infrastructure %s", path, name)
					}
					continue
				}
				dependency := strings.TrimPrefix(name, module)
				ok := false
				for _, prefix := range dependencies {
					if dependency == prefix || strings.HasPrefix(dependency, prefix+"/") || strings.HasSuffix(prefix, "/") && strings.HasPrefix(dependency, prefix) {
						ok = true
					}
				}
				if !ok {
					t.Errorf("%s imports forbidden layer %s", path, dependency)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}
