package internal_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// TestLayerImports checks direct production imports in each constrained layer.
func TestLayerImports(t *testing.T) {
	modulePath, err := exec.Command("go", "list", "-f", "{{.Module.Path}}", ".").Output()
	if err != nil {
		t.Fatalf("resolve module path: %v", err)
	}
	module := strings.TrimSpace(string(modulePath))
	app := module + "/internal/"
	rules := map[string][]string{
		"controller": {app + "storage", app + "model", module + "/global", "gorm.io/gorm", "database/sql"},
		"service":    {app + "storage", app + "model", app + "controller", "github.com/gin-gonic/gin", "gorm.io/gorm", "database/sql"},
		"storage":    {app + "dto", app + "controller", "github.com/gin-gonic/gin"},
	}
	for layer, forbidden := range rules {
		err := filepath.WalkDir(layer, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
			if err != nil {
				return err
			}
			for _, spec := range file.Imports {
				imported, err := strconv.Unquote(spec.Path.Value)
				if err != nil {
					return err
				}
				for _, pkg := range forbidden {
					if imported == pkg || strings.HasPrefix(imported, pkg+"/") {
						t.Errorf("%s: forbidden import %q", path, imported)
					}
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}
