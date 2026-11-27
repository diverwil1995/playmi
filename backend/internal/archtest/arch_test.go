// Package archtest checks the layering described in CLAUDE.md.
package archtest

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const internal = "github.com/diverwil1995/playmi/internal/"

// forbiddenImports lists, per directory, the import paths (including everything below them)
// that its non-test files must not use.
var forbiddenImports = map[string][]string{
	"game": {"net", "os", "database/sql", internal + "httpapi", internal + "realtime", internal + "room"},
	"room": {"net", "database/sql", internal + "httpapi", internal + "realtime"},
	// httpapi -> realtime; the reverse would make a cycle and spread the cookie over two places.
	"realtime": {internal + "httpapi"},
}

// clockFuncs read or wait on the system clock. Games receive the time as an argument instead.
var clockFuncs = map[string]bool{
	"Now": true, "Since": true, "Until": true, "Sleep": true, "After": true,
	"AfterFunc": true, "Tick": true, "NewTimer": true, "NewTicker": true,
}

func TestForbiddenImports(t *testing.T) {
	for dir, forbidden := range forbiddenImports {
		eachFile(t, dir, func(fset *token.FileSet, f *ast.File) {
			for _, imp := range f.Imports {
				path, err := strconv.Unquote(imp.Path.Value)
				if err != nil {
					t.Fatal(err)
				}
				for _, bad := range forbidden {
					if path == bad || strings.HasPrefix(path, bad+"/") {
						t.Errorf("%s: %s must not import %q; see Architecture in CLAUDE.md", fset.Position(imp.Pos()), dir, path)
					}
				}
			}
		})
	}
}

func TestGamesDoNotReadTheClock(t *testing.T) {
	eachFile(t, "game", func(fset *token.FileSet, f *ast.File) {
		ast.Inspect(f, func(n ast.Node) bool {
			if sel, ok := n.(*ast.SelectorExpr); ok {
				if pkg, ok := sel.X.(*ast.Ident); ok && pkg.Name == "time" && clockFuncs[sel.Sel.Name] {
					t.Errorf("%s: games must not call time.%s; take the time as an argument", fset.Position(sel.Pos()), sel.Sel.Name)
				}
			}
			return true
		})
	})
}

// eachFile calls fn for every non-test Go file below internal/<dir>. It fails when there are none,
// so that renaming a directory cannot silently disable a check.
func eachFile(t *testing.T, dir string, fn func(*token.FileSet, *ast.File)) {
	t.Helper()
	count := 0
	err := filepath.WalkDir(filepath.Join("..", dir), func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		count++
		fn(fset, f)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if count == 0 {
		t.Fatalf("no Go files in internal/%s; update this test if it was renamed", dir)
	}
}
