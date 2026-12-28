package testsso

import (
	"go/ast"
	"go/token"
	"sort"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
)

// source_group_member_picks_test.go is the "chosen at resolution" half of
// source_group_member_test.go. A permanent a player picks from a set while
// the ability resolves is a member of that set, not "this" and not "it", so
// the primitive that acts on the pick is applied with ctx.AsGroupMember()
// (ADR 0018 Decision 20). Without the mark, the pick is refused when it is
// the ability's own source, or the permanent its trigger is about, back as a
// new object.

// TestEveryPickFromTheBattlefieldActsOnItAsAGroupMember follows the picked
// cards of every battlefield pick from its handler into each per-permanent
// primitive they reach, through variables and through helpers that are
// handed the context with them.
func TestEveryPickFromTheBattlefieldActsOnItAsAGroupMember(t *testing.T) {
	// Handlers whose pick is made from particular objects the text names
	// ("one of those creatures"), so an object that came back is not one of
	// them and must stay refused.
	exempt := map[string]string{
		"godsendExiled":               "\"exile one of those creatures\": the ones that blocked or were blocked",
		"zurgoOjutaiReturned":         "\"return one of those Dragons\": the ones that dealt the damage",
		"ramblingPossumReturn":        "\"creatures that saddled it this turn\"",
		"gitrogRavenousRidePick":      "\"a creature that saddled it this turn\"",
		"ureniPick":                   "\"put a flying counter on one of them\": the creatures that entered",
		"s82OldB748CannibalizeChosen": "\"exile one of those creatures\": the spell's targets",
		"wickedSlumberSecond":         "\"either of them\": the spell's targets",
		"aerithRescueMissionStun":     "\"one of them\": the spell's targets",
		"sphinxsApproachExile":        "cards in a graveyard; the board read is another part of the spell",
	}

	sc := newGroupScan(t)
	funcs := sc.funcs
	type handler struct {
		key  string // the variable the pick is registered as
		body *ast.FuncType
		code *ast.BlockStmt
		// reveal: the second parameter is the picked cards themselves.
		reveal bool
	}
	var permanents, asked []handler
	asHandler := func(key string, e ast.Expr) (handler, bool) {
		switch x := e.(type) {
		case *ast.FuncLit:
			return handler{key: key, body: x.Type, code: x.Body}, true
		case *ast.Ident:
			if fd := funcs[x.Name]; fd != nil {
				return handler{key: key, body: fd.Type, code: fd.Body}, true
			}
		}
		return handler{}, false
	}
	for _, file := range sc.files {
		register := func(name string, value ast.Expr) {
			call, ok := value.(*ast.CallExpr)
			if !ok || len(call.Args) < 2 {
				return
			}
			last := call.Args[len(call.Args)-1]
			switch lastName(call.Fun) {
			case "RegisterPermanentsPick":
				if def, ok := last.(*ast.CompositeLit); ok {
					for _, field := range []string{"Then", "ThenRun"} {
						if h, ok := asHandler(name, fieldOf(def, field)); ok {
							permanents = append(permanents, h)
						}
					}
				}
			case "AskedPick", "AskedPickRule", "RunThen", "RegisterRevealPick":
				if h, ok := asHandler(name, last); ok {
					h.reveal = lastName(call.Fun) == "RegisterRevealPick"
					asked = append(asked, h)
				}
			}
		}
		ast.Inspect(file, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.ValueSpec:
				for i, v := range x.Values {
					if i < len(x.Names) {
						register(x.Names[i].Name, v)
					}
				}
			case *ast.AssignStmt:
				if len(x.Lhs) == len(x.Rhs) {
					for i := range x.Lhs {
						register(lastName(x.Lhs[i]), x.Rhs[i])
					}
				}
			}
			return true
		})
	}
	// A card pick is over the battlefield when a function that names its key
	// says ZoneBattlefield or reads the board, or hands the key to one that does.
	board := sc.board
	asks := map[string]bool{}
	overTheBoard := func(body ast.Node) bool {
		found := false
		ast.Inspect(body, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok && (id.Name == "ZoneBattlefield" || id.Name == "BattlefieldCardsForEffect" || board[id.Name]) {
				found = true
			}
			return !found
		})
		return found
	}
	for _, d := range sc.decls {
		if !overTheBoard(d) {
			continue
		}
		ast.Inspect(d, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok {
				asks[id.Name] = true
			}
			return true
		})
	}
	for _, d := range sc.decls {
		ast.Inspect(d, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			if callee := funcs[lastName(call.Fun)]; callee != nil && overTheBoard(callee.Body) {
				for _, a := range call.Args {
					asks[lastName(a)] = true
				}
			}
			return true
		})
	}
	handlers := permanents
	for _, h := range asked {
		if asks[h.key] {
			handlers = append(handlers, h)
		}
	}
	if len(permanents) < 100 || len(handlers)-len(permanents) < 50 {
		t.Fatalf("the scan found %d + %d battlefield picks; it no longer recognises them", len(permanents), len(handlers)-len(permanents))
	}

	bad := sc.bad
	seen := map[string]bool{}
	for _, h := range handlers {
		names := fieldNames(h.body.Params)
		if len(names) < 2 {
			continue
		}
		before := len(bad)
		sc.walk(h.key, h.code, names[1], map[string]bool{names[1]: h.reveal}, 4)
		if _, ok := exempt[h.key]; ok {
			if len(bad) > before {
				seen[h.key] = true
			}
			for k := range bad {
				if strings.HasPrefix(k, h.key+" (") {
					delete(bad, k)
				}
			}
		}
	}
	out := sc.report()
	if len(out) > 0 {
		t.Errorf("these picks act on a permanent chosen from the battlefield at resolution without ctx.AsGroupMember(): the source, or the permanent the trigger is about, is refused when it is back as a new object, though it is a member of the set like any other (weaker than printed):\n  %s\n"+
			"Apply the primitive with ctx.AsGroupMember(), or add the pick to the exemption table when the text picks from particular objects (\"one of those creatures\").",
			strings.Join(out, "\n  "))
	}
	for key := range exempt {
		if !seen[key] {
			t.Errorf("exempt pick %s no longer matches the shape: drop it from the table", key)
		}
	}
}

// TestEveryActOnASetReadOffTheBoardIsOnAGroupMember is the same scan from
// the other end: a set read off the board in a function, followed into the
// primitives applied to its members there. It covers what
// TestEveryEachLoopReachesItsMembersAsAGroup does not look at: a primitive
// handed the whole list (PhaseOut's Targets) and the one-candidate shortcut
// of a pick (`Target: tied[0]`).
func TestEveryActOnASetReadOffTheBoardIsOnAGroupMember(t *testing.T) {
	sc := newGroupScan(t)
	for _, file := range sc.files {
		for _, d := range file.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Body == nil {
				continue
			}
			key := sc.fset.Position(file.Pos()).Filename + ":" + fd.Name.Name
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				if lit, ok := n.(*ast.FuncLit); ok {
					sc.walk(key, lit.Body, "", map[string]bool{}, 0)
				}
				return true
			})
			sc.walk(key, fd.Body, "", map[string]bool{}, 0)
		}
	}
	if out := sc.report(); len(out) > 0 {
		t.Errorf("these functions act on members of a set they read off the board without ctx.AsGroupMember(): the source, or the permanent the trigger is about, is refused when it is back as a new object, though it is a member of the set like any other (weaker than printed):\n  %s\n"+
			"Apply the primitive with ctx.AsGroupMember().", strings.Join(out, "\n  "))
	}
}

// groupScan is the effects tree parsed once for the scans that follow a set
// of permanents from where it is read to the primitive that acts on a member.
type groupScan struct {
	ps    primitiveScan
	fset  *token.FileSet
	files []*ast.File
	decls []ast.Decl
	funcs map[string]*ast.FuncDecl // top-level functions, by name
	board map[string]bool          // the functions that return a set read off the board
	bad   map[string]bool
}

func newGroupScan(t *testing.T) *groupScan {
	t.Helper()
	sc := &groupScan{ps: scanPrimitives(t), fset: token.NewFileSet(), funcs: map[string]*ast.FuncDecl{}, bad: map[string]bool{}}
	files, err := effectstest.FlatGlob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		file, err := effectstest.FlatParseFile(sc.fset, f, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		sc.files = append(sc.files, file)
		sc.decls = append(sc.decls, file.Decls...)
		for _, d := range file.Decls {
			if fd, ok := d.(*ast.FuncDecl); ok && fd.Recv == nil && fd.Body != nil {
				sc.funcs[fd.Name.Name] = fd
			}
		}
	}
	sc.board = boardReaders(sc.funcs)
	return sc
}

// report is what the walks found, sorted.
func (sc *groupScan) report() []string {
	var out []string
	for k := range sc.bad {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// perPermanent is e as a literal of a primitive that acts on named
// permanents and asks whether each is a new object, nil for anything else.
func (sc *groupScan) perPermanent(e ast.Expr) *ast.CompositeLit {
	if p, ok := e.(*ast.ParenExpr); ok {
		e = p.X
	}
	cl, ok := e.(*ast.CompositeLit)
	if !ok {
		return nil
	}
	name := lastName(cl.Type)
	if st := sc.ps.structs[name]; st == nil || !sc.ps.guarded[name] || !actsOnACard(st) {
		return nil
	}
	return cl
}

// walk judges one function. `picked` holds the names that carry members of
// the set, seeded by the caller; a pick handler's answer (its second
// parameter) carries them in .Picked, .Cards() and .Picks(). Every per-permanent
// primitive applied to one of them without ctx.AsGroupMember() is recorded, here
// and, `depth` calls down, in the helpers they are handed to.
func (sc *groupScan) walk(key string, code *ast.BlockStmt, answer string, picked map[string]bool, depth int) {
	carries := func(e ast.Expr) bool {
		found := false
		if e != nil {
			ast.Inspect(e, func(n ast.Node) bool {
				switch x := n.(type) {
				case *ast.SelectorExpr:
					if x.Sel.Name == "BattlefieldCardsForEffect" || (x.Sel.Name == "Cards" && strings.HasSuffix(effectstest.ExprString(x.X), "Battlefield")) {
						found = true
						return false
					}
					if id, ok := x.X.(*ast.Ident); ok && answer != "" && id.Name == answer {
						found = found || x.Sel.Name == "Picked" || x.Sel.Name == "Cards" || x.Sel.Name == "Picks" || x.Sel.Name == "By"
						return false
					}
				case *ast.Ident:
					found = found || picked[x.Name] || sc.board[x.Name]
				case *ast.FuncLit:
					return false
				}
				return !found
			})
		}
		return found
	}
	for changed := true; changed; {
		changed = false
		mark := func(e ast.Expr) {
			if id, ok := e.(*ast.Ident); ok && id.Name != "_" && id.Name != "err" && id.Name != "ok" && id.Name != "ctx" && !picked[id.Name] {
				picked[id.Name] = true
				changed = true
			}
		}
		ast.Inspect(code, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.RangeStmt:
				if carries(x.X) && x.Value != nil {
					mark(x.Value)
				}
			case *ast.AssignStmt:
				for i, r := range x.Rhs {
					if !carries(r) {
						continue
					}
					if len(x.Lhs) == len(x.Rhs) {
						mark(x.Lhs[i])
					} else {
						mark(x.Lhs[0])
					}
				}
			}
			return true
		})
	}
	marked := func(arg ast.Expr) bool {
		if strings.Contains(effectstest.ExprString(arg), "AsGroupMember") {
			return true
		}
		id, ok := arg.(*ast.Ident)
		if !ok {
			return false
		}
		found := false
		ast.Inspect(code, func(n ast.Node) bool {
			if as, ok := n.(*ast.AssignStmt); ok && len(as.Lhs) == 1 && len(as.Rhs) == 1 {
				if l, ok := as.Lhs[0].(*ast.Ident); ok && l.Name == id.Name && strings.Contains(effectstest.ExprString(as.Rhs[0]), "AsGroupMember") {
					found = true
				}
			}
			return !found
		})
		return found
	}
	ast.Inspect(code, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || len(call.Args) == 0 {
			return true
		}
		if sel, ok := call.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Apply" {
			if cl := sc.perPermanent(sel.X); cl != nil && !marked(call.Args[0]) &&
				(carries(fieldOf(cl, "Target")) || carries(fieldOf(cl, "Targets")) || carries(fieldOf(cl, "Card"))) {
				sc.bad[key+" ("+sc.fset.Position(call.Pos()).String()+")"] = true
			}
			return true
		}
		fd := sc.funcs[lastName(call.Fun)]
		if fd == nil || depth == 0 || marked(call.Args[0]) || !strings.HasSuffix(paramType(fd, 0), "Context") {
			return true
		}
		sub, names := map[string]bool{}, paramNames(fd)
		for i, a := range call.Args {
			if i < len(names) && carries(a) {
				sub[names[i]] = true
			}
		}
		if len(sub) > 0 {
			sc.walk(key, fd.Body, "", sub, depth-1)
		}
		return true
	})
}

// lastName is the final identifier of a name or a qualified name.
func lastName(e ast.Expr) string {
	switch x := e.(type) {
	case *ast.Ident:
		return x.Name
	case *ast.SelectorExpr:
		return x.Sel.Name
	}
	return ""
}

// fieldOf is a composite literal's value for one field, nil when unset.
func fieldOf(cl *ast.CompositeLit, name string) ast.Expr {
	for _, e := range cl.Elts {
		if kv, ok := e.(*ast.KeyValueExpr); ok && lastName(kv.Key) == name {
			return kv.Value
		}
	}
	return nil
}

func fieldNames(fl *ast.FieldList) []string {
	var out []string
	for _, f := range fl.List {
		for _, n := range f.Names {
			out = append(out, n.Name)
		}
	}
	return out
}

func paramNames(fd *ast.FuncDecl) []string { return fieldNames(fd.Type.Params) }

func paramType(fd *ast.FuncDecl, i int) string {
	n := 0
	for _, f := range fd.Type.Params.List {
		if i < n+len(f.Names) {
			return effectstest.ExprString(f.Type)
		}
		n += len(f.Names)
	}
	return ""
}

// boardReaders names the functions that return a set read off the board:
// a []uuid.UUID or a []game.Card, read there or by another board reader.
func boardReaders(funcs map[string]*ast.FuncDecl) map[string]bool {
	readers := map[string]bool{}
	reads := func(body *ast.BlockStmt) bool {
		found := false
		inspectShallow(body, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.SelectorExpr:
				if x.Sel.Name == "BattlefieldCardsForEffect" ||
					(x.Sel.Name == "Cards" && strings.HasSuffix(effectstest.ExprString(x.X), "Battlefield")) {
					found = true
				}
			case *ast.CallExpr:
				if id, ok := x.Fun.(*ast.Ident); ok && readers[id.Name] {
					found = true
				}
			}
			return !found
		})
		return found
	}
	for changed := true; changed; {
		changed = false
		for name, fd := range funcs {
			if readers[name] || fd.Type.Results == nil {
				continue
			}
			for _, r := range fd.Type.Results.List {
				if typ := effectstest.ExprString(r.Type); (typ == "[]uuid.UUID" || typ == "[]Card" || typ == "[]game.Card") && reads(fd.Body) {
					readers[name] = true
					changed = true
					break
				}
			}
		}
	}
	return readers
}
