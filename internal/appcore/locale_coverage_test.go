package appcore

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"unicode"
)

// engineDisplayStrings collects strings the sync engine hands to the UI as-is:
// DestinationState constants, Stage/Error assignments, and errors.New texts.
func engineDisplayStrings(t *testing.T) map[string]string {
	t.Helper()
	dir := filepath.Join("..", "syncengine")
	fset := token.NewFileSet()
	files, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	add := func(lit ast.Expr, why string) {
		bl, ok := lit.(*ast.BasicLit)
		if !ok || bl.Kind != token.STRING {
			return
		}
		s, err := strconv.Unquote(bl.Value)
		if err != nil || !strings.ContainsFunc(s, func(r rune) bool { return unicode.Is(unicode.Han, r) }) {
			return
		}
		out[s] = fset.Position(bl.Pos()).String() + " (" + why + ")"
	}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, f, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(file, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.ValueSpec:
				if id, ok := n.Type.(*ast.Ident); ok && id.Name == "DestinationState" {
					for _, v := range n.Values {
						add(v, "DestinationState")
					}
				}
			case *ast.AssignStmt:
				for i, lhs := range n.Lhs {
					if sel, ok := lhs.(*ast.SelectorExpr); ok && (sel.Sel.Name == "Stage" || sel.Sel.Name == "Error") && i < len(n.Rhs) {
						add(n.Rhs[i], sel.Sel.Name)
					}
				}
			case *ast.KeyValueExpr:
				if id, ok := n.Key.(*ast.Ident); ok && id.Name == "Stage" {
					add(n.Value, "Stage")
				}
			case *ast.CallExpr:
				if sel, ok := n.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "New" && len(n.Args) == 1 {
					if pkg, ok := sel.X.(*ast.Ident); ok && pkg.Name == "errors" {
						add(n.Args[0], "errors.New")
					}
				}
			}
			return true
		})
	}
	if len(out) == 0 {
		t.Fatal("found no engine display strings; parser walk is broken")
	}
	return out
}

func TestEngineDisplayStringsHaveTranslations(t *testing.T) {
	want := engineDisplayStrings(t)
	for _, o := range []OutcomeState{OutcomeRunning, OutcomeSucceeded, OutcomeFailed, OutcomeStopped} {
		want[string(o)] = "OutcomeState"
	}
	for _, loc := range []string{"en", "ja", "zh-Hans", "zh-Hant"} {
		data, err := os.ReadFile(filepath.Join("..", "..", "locales", loc+".json"))
		if err != nil {
			t.Fatal(err)
		}
		var cat map[string]string
		if err := json.Unmarshal(data, &cat); err != nil {
			t.Fatalf("%s: %v", loc, err)
		}
		for s, where := range want {
			if _, ok := cat[s]; !ok {
				t.Errorf("%s.json missing %q from %s", loc, s, where)
			}
		}
	}
}
