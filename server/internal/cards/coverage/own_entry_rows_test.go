package coverage

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// own_entry_rows_test.go is #8687's guard: a row that watches only
// EventETB and whose condition holds only for its own object's entry
// declares game.TriggeredAbility.Enters. The registry sets it for a bare
// Self (effects.IsWhenThisEntersRow) and can't look inside any other
// condition, so "When this enters, if …" goes through
// effects.WhenThisEntersIf, or sets Enters in the literal. Without it the
// trigger-order check reads a permanent in play as watching every entry
// (#7813), and the bot prices a trigger already used (#7637).
//
// The test reads the source, since a compiled condition can't be asked
// what it implies. TestEntersRowsMatchOnlyTheirOwnEntry is the other
// direction: no row that sets Enters matches another object's entry.

const effectsDir = "../effects"

// ownEntryConds finds the conditions that imply the row's own entry.
type ownEntryConds struct {
	named map[string]bool // functions known to imply it, by bare name
}

// implies reports whether the condition expression x holds only for the
// row's own object.
func (o ownEntryConds) implies(x ast.Expr) bool {
	switch x := x.(type) {
	case *ast.Ident:
		return o.named[x.Name]
	case *ast.SelectorExpr:
		return o.named[x.Sel.Name]
	case *ast.FuncLit:
		return o.bodyImplies(x.Body)
	case *ast.CallExpr:
		if calleeName(x) != "AllOf" {
			return false
		}
		for _, a := range x.Args {
			if o.implies(a) {
				return true
			}
		}
	}
	return false
}

// bodyImplies reads the two shapes the catalog writes: a leading guard
// that returns false for any other object, and a returned conjunction
// with the test in it.
func (o ownEntryConds) bodyImplies(b *ast.BlockStmt) bool {
	for _, s := range b.List {
		switch s := s.(type) {
		case *ast.IfStmt:
			if returnsFalse(s.Body) && o.excludesOthers(s.Cond) {
				return true
			}
			if !returnsFalse(s.Body) {
				return false
			}
		case *ast.ReturnStmt:
			return len(s.Results) == 1 && o.conjunctionImplies(s.Results[0])
		default:
			return false
		}
	}
	return false
}

func (o ownEntryConds) conjunctionImplies(x ast.Expr) bool {
	switch x := x.(type) {
	case *ast.ParenExpr:
		return o.conjunctionImplies(x.X)
	case *ast.BinaryExpr:
		if x.Op == token.LAND {
			return o.conjunctionImplies(x.X) || o.conjunctionImplies(x.Y)
		}
		return x.Op == token.EQL && comparesEventToSource(x)
	case *ast.CallExpr:
		return o.named[calleeName(x)]
	}
	return false
}

// excludesOthers: the guard is true for every other object.
func (o ownEntryConds) excludesOthers(x ast.Expr) bool {
	switch x := x.(type) {
	case *ast.ParenExpr:
		return o.excludesOthers(x.X)
	case *ast.UnaryExpr:
		return x.Op == token.NOT && o.conjunctionImplies(x.X)
	case *ast.BinaryExpr:
		if x.Op == token.LOR {
			return o.excludesOthers(x.X) || o.excludesOthers(x.Y)
		}
		return x.Op == token.NEQ && comparesEventToSource(x)
	}
	return false
}

func comparesEventToSource(x *ast.BinaryExpr) bool {
	sel := func(e ast.Expr) string {
		if s, ok := e.(*ast.SelectorExpr); ok {
			return s.Sel.Name
		}
		return ""
	}
	a, b := sel(x.X), sel(x.Y)
	return a == "CardID" && b == "InstanceID" || a == "InstanceID" && b == "CardID"
}

func returnsFalse(b *ast.BlockStmt) bool {
	if len(b.List) != 1 {
		return false
	}
	r, ok := b.List[0].(*ast.ReturnStmt)
	if !ok || len(r.Results) != 1 {
		return false
	}
	id, ok := r.Results[0].(*ast.Ident)
	return ok && id.Name == "false"
}

func calleeName(c *ast.CallExpr) string {
	switch f := c.Fun.(type) {
	case *ast.Ident:
		return f.Name
	case *ast.SelectorExpr:
		return f.Sel.Name
	}
	return ""
}

func isBareSelf(x ast.Expr) bool {
	name := ""
	switch x := x.(type) {
	case *ast.Ident:
		name = x.Name
	case *ast.SelectorExpr:
		name = x.Sel.Name
	}
	return name == "Self" || name == "B06SelfETB"
}

func isEventETB(x ast.Expr) bool {
	s, ok := x.(*ast.SelectorExpr)
	return ok && s.Sel.Name == "EventETB"
}

// undeclared lists the rows of file f that imply their own entry and
// don't declare it.
func (o ownEntryConds) undeclared(f *ast.File) []token.Pos {
	var out []token.Pos
	ast.Inspect(f, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.CallExpr:
			if calleeName(n) == "On" && len(n.Args) >= 2 && isEventETB(n.Args[0]) && !isBareSelf(n.Args[1]) && o.implies(n.Args[1]) {
				out = append(out, n.Pos())
			}
		case *ast.CompositeLit:
			fields := map[string]ast.Expr{}
			for _, e := range n.Elts {
				if kv, ok := e.(*ast.KeyValueExpr); ok {
					if k, ok := kv.Key.(*ast.Ident); ok {
						fields[k.Name] = kv.Value
					}
				}
			}
			watches, ok := fields["Watches"].(*ast.CompositeLit)
			cond := fields["AppliesTo"]
			if !ok || cond == nil || len(watches.Elts) != 1 || !isEventETB(watches.Elts[0]) {
				return true
			}
			if fields["Enters"] == nil && !isBareSelf(cond) && o.implies(cond) {
				out = append(out, n.Pos())
			}
		}
		return true
	})
	return out
}

func TestOwnEntryRowsDeclareEnters(t *testing.T) {
	fset := token.NewFileSet()
	var files []*ast.File
	err := filepath.WalkDir(effectsDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == "tests" || d.Name() == "effectstest" || d.Name() == "testdata") {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if s := string(src); !strings.Contains(s, "EventETB") && !strings.Contains(s, "InstanceID") {
			return nil
		}
		f, err := parser.ParseFile(fset, path, src, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		files = append(files, f)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	// The named conditions first, to a fixed point: SelfEnteredUntapped
	// calls B27SelfEnteredUntapped, which holds the comparison.
	conds := ownEntryConds{named: map[string]bool{"Self": true, "B06SelfETB": true}}
	for changed := true; changed; {
		changed = false
		for _, f := range files {
			for _, d := range f.Decls {
				fn, ok := d.(*ast.FuncDecl)
				if !ok || fn.Recv != nil || fn.Body == nil || conds.named[fn.Name.Name] || !returnsOneBool(fn) {
					continue
				}
				if conds.bodyImplies(fn.Body) {
					conds.named[fn.Name.Name] = true
					changed = true
				}
			}
		}
	}
	for _, name := range []string{"SelfEnteredUntapped", "EntersDuringDeclareAttackers", "soulbondThisEntered", "ArchfiendsVesselReturned"} {
		if !conds.named[name] {
			t.Errorf("%s is not read as its own entry; the scan no longer sees the catalog's conditions", name)
		}
	}
	for _, f := range files {
		for _, pos := range conds.undeclared(f) {
			t.Errorf("%s: this row triggers only on its own entry and doesn't declare Enters; use effects.WhenThisEntersIf, or set Enters in the literal", fset.Position(pos))
		}
	}
}

func returnsOneBool(fn *ast.FuncDecl) bool {
	r := fn.Type.Results
	if r == nil || len(r.List) != 1 || len(r.List[0].Names) > 1 {
		return false
	}
	id, ok := r.List[0].Type.(*ast.Ident)
	return ok && id.Name == "bool"
}

// The scan's own cases: each shape it must flag, and the near misses it
// must not.
func TestOwnEntryScanReadsTheCatalogsShapes(t *testing.T) {
	conds := ownEntryConds{named: map[string]bool{"Self": true}}
	const sig = "func(ev game.Event, source *game.Card, l game.Characteristic, g *game.Game) bool "
	for _, c := range []struct {
		name, row string
		want      int
	}{
		{"closure", "On(game.EventETB, " + sig + "{ return ev.CardID == source.InstanceID && source.GiftPromised() }, l, e)", 1},
		{"Self and a condition", "On(game.EventETB, " + sig + "{ return x(g) && Self(ev, source, l, g) }, l, e)", 1},
		{"guard first", "On(game.EventETB, " + sig + "{ if ev.CardID != source.InstanceID { return false }; return x(g) }, l, e)", 1},
		{"AllOf", "effects.On(game.EventETB, effects.AllOf(effects.Self, kicked), l, e)", 1},
		{"literal", "game.TriggeredAbility{Watches: []game.EventKind{game.EventETB}, AppliesTo: effects.AllOf(effects.Self, kicked)}", 1},
		{"literal that declares it", "game.TriggeredAbility{Watches: []game.EventKind{game.EventETB}, Enters: true, AppliesTo: effects.AllOf(effects.Self, kicked)}", 0},
		{"bare Self, set by the registry", "On(game.EventETB, Self, l, e)", 0},
		{"this or another", "On(game.EventETB, " + sig + "{ return ev.CardID == source.InstanceID || ally(ev, g) }, l, e)", 0},
		{"this, returned early", "On(game.EventETB, " + sig + "{ if ev.CardID == source.InstanceID { return true }; return ally(ev, g) }, l, e)", 0},
		{"another", "On(game.EventETB, " + sig + "{ if ev.CardID == source.InstanceID { return false }; return ally(ev, g) }, l, e)", 0},
		{"another event", "On(game.EventLTB, AllOf(Self, kicked), l, e)", 0},
		{"two events", "game.TriggeredAbility{Watches: []game.EventKind{game.EventETB, game.EventAttack}, AppliesTo: AllOf(Self, kicked)}", 0},
	} {
		f, err := parser.ParseFile(token.NewFileSet(), "row.go", "package p\nvar _ = "+c.row, 0)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if got := len(conds.undeclared(f)); got != c.want {
			t.Errorf("%s: %d rows flagged, want %d", c.name, got, c.want)
		}
	}
}
