package testsp

import (
	"go/ast"
	"go/token"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
)

// TestPreventionStaticsDeclareWhatTheyName is CR 801.13b's census (#9147,
// ADR 0250 §3): at an Emperor table a prevention static is held to its
// controller's range of influence by what it names (the source, the
// recipient, both, neither or either), and only a row that says which can
// be held to it. So every catalog ReplacementEffect literal that declares
// `Prevention: true` also declares PreventionNames. The engine's own
// shields (scoped records, protection) are gated by their kind instead
// and are not read here.
func TestPreventionStaticsDeclareWhatTheyName(t *testing.T) {
	fset := token.NewFileSet()
	entries, err := effectstest.FlatReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	var problems []string
	rows := 0
	for _, e := range entries {
		name := e.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := effectstest.FlatParseFile(fset, filepath.Join(".", name), nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			lit, ok := n.(*ast.CompositeLit)
			if !ok {
				return true
			}
			prevents, declares := false, false
			for _, el := range lit.Elts {
				kv, ok := el.(*ast.KeyValueExpr)
				if !ok {
					continue
				}
				id, ok := kv.Key.(*ast.Ident)
				if !ok {
					continue
				}
				switch id.Name {
				case "Prevention":
					if v, ok := kv.Value.(*ast.Ident); ok && v.Name == "true" {
						prevents = true
					}
				case "PreventionNames":
					declares = true
				}
			}
			if prevents {
				rows++
				if !declares {
					problems = append(problems, fset.Position(lit.Pos()).String()+": a Prevention row declares no PreventionNames (CR 801.13b)")
				}
			}
			return true
		})
	}
	if rows < 60 {
		t.Fatalf("read %d Prevention rows; the census is not reading the catalog", rows)
	}
	sort.Strings(problems)
	for _, p := range problems {
		t.Error(p)
	}
}
