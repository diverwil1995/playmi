// Package archtest checks the layering and the repository rules described in CLAUDE.md.
package archtest

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

const internal = "github.com/diverwil1995/playmi/internal/"

// layers lists every top-level directory under internal/. Each game lives in its own directory under game/.
var layers = map[string]bool{
	"archtest": true, "content": true, "game": true, "httpapi": true, "realtime": true, "room": true, "web": true,
}

// forbiddenImports lists, per directory, the import paths (including everything below them)
// that its non-test files must not use.
var forbiddenImports = map[string][]string{
	// Games are pure logic: no network, files, database or concurrency. They may use encoding/json to decode
	// their own action payloads.
	"game": {
		"net", "os", "database/sql", "sync", "crypto/rand",
		internal + "httpapi", internal + "realtime", internal + "room",
	},
	// Views leave room as structs; the write loop in realtime encodes them.
	"room": {"net", "database/sql", "encoding/json", internal + "httpapi", internal + "realtime"},
	// httpapi -> realtime; the reverse would make a cycle and spread the cookie over two places.
	"realtime": {internal + "httpapi"},
	// The pages know nothing of rooms or games; cmd/server hands them to httpapi as a plain http.Handler.
	"web": {internal + "content", internal + "game", internal + "httpapi", internal + "realtime", internal + "room"},
}

// clockFuncs read or wait on the system clock. Games receive the time as an argument instead.
var clockFuncs = map[string]bool{
	"Now": true, "Since": true, "Until": true, "Sleep": true, "After": true,
	"AfterFunc": true, "Tick": true, "NewTimer": true, "NewTicker": true,
}

// randAllowed are the parts of math/rand that do not use the global source.
var randAllowed = map[string]bool{
	"New": true, "NewPCG": true, "NewChaCha8": true, "NewSource": true, "NewZipf": true,
	"Rand": true, "Source": true, "PCG": true, "ChaCha8": true, "Zipf": true,
}

// textAllowed lists the paths, relative to the repository root, that may contain non-ASCII text.
var textAllowed = []string{"backend/internal/content/", "frontend/messages/"}

func TestPackagesBelongToALayer(t *testing.T) {
	entries, err := os.ReadDir("..")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.IsDir() && !layers[e.Name()] {
			t.Errorf("internal/%s is not a known layer; decide where it sits in the dependency order, "+
				"add it to layers and forbiddenImports in archtest, and describe it in Layout in CLAUDE.md", e.Name())
		}
	}
}

func TestForbiddenImports(t *testing.T) {
	for dir, forbidden := range forbiddenImports {
		eachFile(t, dir, func(fset *token.FileSet, f *ast.File) {
			for _, imp := range f.Imports {
				path := importPath(t, imp)
				for _, bad := range forbidden {
					if path == bad || strings.HasPrefix(path, bad+"/") {
						t.Errorf("%s: %s must not import %q; see Architecture in CLAUDE.md", fset.Position(imp.Pos()), dir, path)
					}
				}
			}
		})
	}
}

func TestGamesTakeTimeAndRandomnessAsArguments(t *testing.T) {
	eachFile(t, "game", func(fset *token.FileSet, f *ast.File) {
		names := importNames(t, f)
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.GoStmt:
				t.Errorf("%s: games must not start goroutines; concurrency belongs to room", fset.Position(n.Pos()))
			case *ast.SelectorExpr:
				pkg, ok := n.X.(*ast.Ident)
				if !ok {
					return true
				}
				switch names[pkg.Name] {
				case "time":
					if clockFuncs[n.Sel.Name] {
						t.Errorf("%s: games must not call time.%s; take the time as an argument", fset.Position(n.Pos()), n.Sel.Name)
					}
				case "math/rand", "math/rand/v2":
					if !randAllowed[n.Sel.Name] {
						t.Errorf("%s: games must not use the global random source (rand.%s); build a *rand.Rand from "+
							"the seed the match receives, so that a match can be replayed", fset.Position(n.Pos()), n.Sel.Name)
					}
				}
			}
			return true
		})
	})
}

func TestEveryGameHasARulebook(t *testing.T) {
	rulebooks := map[string]bool{}
	docs, err := filepath.Glob(filepath.Join(repoRoot(t), "docs", "games", "*.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, doc := range docs {
		rulebooks[strings.ReplaceAll(strings.TrimSuffix(filepath.Base(doc), ".md"), "-", "")] = true
	}
	games, err := os.ReadDir(filepath.Join("..", "game"))
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, g := range games {
		if !g.IsDir() {
			continue
		}
		count++
		if !rulebooks[g.Name()] {
			t.Errorf("internal/game/%s has no rulebook; write docs/games/<name>.md first "+
				"(hyphens in the file name are dropped in the package name, e.g. flag-memory.md -> flagmemory)", g.Name())
		}
	}
	if count == 0 {
		t.Fatal("no games in internal/game; update this test if they moved")
	}
}

// TestRepositoryIsASCII enforces decision 11 and the conventions: code and documents are in English, user-facing
// text lives in content and translation files, and files have no emoji.
func TestRepositoryIsASCII(t *testing.T) {
	root := repoRoot(t)
	out, err := exec.CommandContext(t.Context(), "git", "-C", root, "ls-files", "-z", "--cached", "--others", "--exclude-standard").Output()
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00") {
		if allowedText(path) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(root, path))
		if os.IsNotExist(err) {
			continue // deleted but not yet staged
		}
		if err != nil {
			t.Fatal(err)
		}
		if bytes.IndexByte(data, 0) >= 0 {
			continue // binary
		}
		for i, line := range strings.Split(string(data), "\n") {
			for col, r := range line {
				if r >= utf8.RuneSelf {
					t.Errorf("%s:%d:%d: non-ASCII character %q; user-facing text goes in translation or content files "+
						"(decision 11), and files have no emoji", path, i+1, col+1, r)
					break
				}
			}
		}
	}
}

func allowedText(path string) bool {
	for _, prefix := range textAllowed {
		if strings.HasPrefix(path, prefix) {
			return true
		}
	}
	return false
}

func repoRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func importPath(t *testing.T, imp *ast.ImportSpec) string {
	t.Helper()
	path, err := strconv.Unquote(imp.Path.Value)
	if err != nil {
		t.Fatal(err)
	}
	return path
}

// importNames maps the name each import is used under in f to its path, so that an alias cannot hide a call.
func importNames(t *testing.T, f *ast.File) map[string]string {
	t.Helper()
	names := map[string]string{}
	for _, imp := range f.Imports {
		path := importPath(t, imp)
		name := filepath.Base(path)
		if path == "math/rand/v2" {
			name = "rand"
		}
		if imp.Name != nil {
			name = imp.Name.Name
		}
		names[name] = path
	}
	return names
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
