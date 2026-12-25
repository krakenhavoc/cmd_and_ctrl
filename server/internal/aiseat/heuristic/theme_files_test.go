package heuristic

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"path/filepath"
	"reflect"
	"testing"
)

// Config only embeds the theme structs of the config_<theme>.go files. A
// field added to Config itself would be the list every bot branch edits
// again, and two themes with a field of one name would leave cfg.Name and
// the arena's `heuristic-without:<Name>` pointing at neither.
func TestConfigIsItsThemes(t *testing.T) {
	typ := reflect.TypeFor[Config]()
	home := map[string]string{}
	for i := range typ.NumField() {
		theme := typ.Field(i)
		if !theme.Anonymous || theme.Type.Kind() != reflect.Struct {
			t.Errorf("Config has the field %s of its own; put it in the config_<theme>.go it belongs to", theme.Name)
			continue
		}
		for j := range theme.Type.NumField() {
			name := theme.Type.Field(j).Name
			if other := home[name]; other != "" {
				t.Errorf("%s is a field of both %s and %s", name, other, theme.Name)
			}
			home[name] = theme.Name
			if f, ok := typ.FieldByName(name); !ok || len(f.Index) != 2 {
				t.Errorf("%s.%s is not read as cfg.%s", theme.Name, name, name)
			}
		}
	}
}

// .gitattributes merges the theme files with git's union driver: both sides'
// lines stay, so two branches that add a switch at one place do not conflict.
// If both change one default, both assignments stay too, and the last would
// win unseen.
func TestThemeFilesAssignEachFieldOnce(t *testing.T) {
	files, err := filepath.Glob("config_*.go")
	if err != nil || len(files) == 0 {
		t.Fatalf("no theme files: %v", err)
	}
	fset := token.NewFileSet()
	for _, name := range files {
		f, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range f.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok {
				continue
			}
			seen := map[string]bool{}
			for _, st := range fn.Body.List {
				set, ok := st.(*ast.AssignStmt)
				if !ok || len(set.Lhs) != 1 {
					t.Errorf("%s: only assignments belong in %s", fset.Position(st.Pos()), fn.Name.Name)
					continue
				}
				field := types.ExprString(set.Lhs[0])
				if seen[field] {
					t.Errorf("%s: %s is assigned twice in %s", fset.Position(st.Pos()), field, fn.Name.Name)
				}
				seen[field] = true
			}
		}
	}
}
