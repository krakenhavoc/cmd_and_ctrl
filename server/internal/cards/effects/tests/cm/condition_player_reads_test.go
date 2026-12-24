package testscm

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
)

// condition_player_reads_test.go — #7660: the trigger-order check takes
// a life gain or a draw to change no board condition, so a condition (or
// a CreateTokensForEach-style count) that reads a life total or a hand
// must declare it (CondPlayers, InterveningIfPlayers, or the count's
// Reads). One that doesn't loses its order prompt, and with it the
// trigger.
//
// The scan is over source, so it sees a read a short-circuit hides on
// every board a test would build. It starts at each expression that
// becomes a condition's test:
//
//   - a func field of a CondBoard, CondPlayers or counted-step literal,
//   - the argument a wrapper passes to one (InterveningIfYou's test),
//     found at every call of the wrapper, through wrappers of wrappers,
//   - the Holds method of any other type whose Condition declares a read,
//
// and follows it through every function, method and package variable of
// the effects tree it names, matching a method by name alone. A `.Life`
// or `.Hand` on the way is a read. In package game it looks one call
// deep: an accessor that reads either itself counts, and a lookup that
// searches every zone for a card ID does not.

// condScan is the parsed effects tree and package game.
type condScan struct {
	fset  *token.FileSet
	funcs map[string]condBody   // pkg.Name: functions and package variables
	meths map[string][]condBody // pkg.Name: methods, one per receiver
	files map[string][]*ast.File
}

// condBody is a function's body or a variable's value.
type condBody struct {
	id, pkg, recv string
	node          ast.Node
}

// condRoot is one expression that becomes a condition's test, inside fn
// (nil at package level), with what the condition declares.
type condRoot struct {
	pkg   string
	fn    *ast.FuncDecl
	expr  ast.Node
	reads ast.Expr
	board bool
	where string
}

func newCondScan() *condScan {
	return &condScan{
		fset: token.NewFileSet(), funcs: map[string]condBody{},
		meths: map[string][]condBody{}, files: map[string][]*ast.File{},
	}
}

func (s *condScan) add(pkg string, f *ast.File) {
	s.files[pkg] = append(s.files[pkg], f)
	for _, d := range f.Decls {
		switch d := d.(type) {
		case *ast.FuncDecl:
			k := pkg + "." + d.Name.Name
			switch {
			case d.Body == nil || d.Name.Name == "init":
			case d.Recv == nil:
				s.funcs[k] = condBody{id: k, pkg: pkg, node: d.Body}
			default:
				recv := condTypeName(d.Recv.List[0].Type)
				s.meths[k] = append(s.meths[k], condBody{id: pkg + "." + recv + "." + d.Name.Name, pkg: pkg, recv: recv, node: d.Body})
			}
		case *ast.GenDecl:
			for _, sp := range d.Specs {
				if vs, ok := sp.(*ast.ValueSpec); ok && d.Tok == token.VAR {
					for i, n := range vs.Names {
						if i < len(vs.Values) && n.Name != "_" {
							k := pkg + "." + n.Name
							s.funcs[k] = condBody{id: k, pkg: pkg, node: vs.Values[i]}
						}
					}
				}
			}
		}
	}
}

// condTypeName is a type expression's own name, without its package,
// pointer or type arguments.
func condTypeName(e ast.Expr) string {
	switch e := e.(type) {
	case *ast.StarExpr:
		return condTypeName(e.X)
	case *ast.IndexExpr:
		return condTypeName(e.X)
	case *ast.SelectorExpr:
		return e.Sel.Name
	case *ast.Ident:
		return e.Name
	}
	return ""
}

// resolve is the pkg.Name an expression in pkg names.
func (s *condScan) resolve(pkg string, e ast.Expr) string {
	switch e := e.(type) {
	case *ast.Ident:
		return pkg + "." + e.Name
	case *ast.SelectorExpr:
		if x, ok := e.X.(*ast.Ident); ok {
			return x.Name + "." + e.Sel.Name
		}
	}
	return ""
}

func (s *condScan) at(n ast.Node) string {
	p := s.fset.Position(n.Pos())
	return fmt.Sprintf("%s:%d", filepath.Base(p.Filename), p.Line)
}

// condIdents is every identifier in n.
func condIdents(n ast.Node) map[string]bool {
	out := map[string]bool{}
	if n != nil {
		ast.Inspect(n, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok {
				out[id.Name] = true
			}
			return true
		})
	}
	return out
}

// condParams is a function's parameter names, in order, and whether the
// last is variadic.
func condParams(fn *ast.FuncDecl) (names []string, variadic bool) {
	for _, fl := range fn.Type.Params.List {
		_, variadic = fl.Type.(*ast.Ellipsis)
		if len(fl.Names) == 0 {
			names = append(names, "_")
		}
		for _, n := range fl.Names {
			names = append(names, n.Name)
		}
	}
	return names, variadic
}

// declaring reports whether a method declares a condition read: it names
// a game.FootprintCond, itself or through one plain function.
func (s *condScan) declaring(b condBody, deep bool) bool {
	for name := range condIdents(b.node) {
		if strings.HasPrefix(name, "FootprintCond") && name != "FootprintCondition" {
			return true
		}
		if f, ok := s.funcs[b.pkg+"."+name]; ok && deep && s.declaring(f, false) {
			return true
		}
	}
	return false
}

// roots finds every condition test in the tree.
func (s *condScan) roots() []condRoot {
	var roots []condRoot
	declares := map[string]bool{} // pkg.Type of a condition or counted step
	for _, name := range []string{"Condition", "footprints"} {
		for pkg := range s.files {
			for _, m := range s.meths[pkg+"."+name] {
				if pkg == "game" || !s.declaring(m, true) {
					continue
				}
				declares[pkg+"."+m.recv] = true
				for _, h := range s.meths[pkg+".Holds"] {
					if h.recv == m.recv {
						roots = append(roots, condRoot{pkg: pkg, expr: h.node, where: h.id})
					}
				}
			}
		}
	}

	type call struct {
		pkg string
		fn  *ast.FuncDecl
		*ast.CallExpr
	}
	calls := map[string][]call{}
	var literals []condRoot
	for pkg, files := range s.files {
		if pkg == "game" {
			continue
		}
		for _, f := range files {
			for _, d := range f.Decls {
				fn, _ := d.(*ast.FuncDecl)
				ast.Inspect(d, func(n ast.Node) bool {
					switch n := n.(type) {
					case *ast.CallExpr:
						if k := s.resolve(pkg, n.Fun); k != "" {
							calls[k] = append(calls[k], call{pkg, fn, n})
						}
					case *ast.CompositeLit:
						if n.Type == nil || !declares[s.resolve(pkg, n.Type)] {
							return true
						}
						r := condRoot{pkg: pkg, fn: fn, where: s.at(n)}
						for _, el := range n.Elts {
							if kv, ok := el.(*ast.KeyValueExpr); ok {
								switch key, _ := kv.Key.(*ast.Ident); {
								case key == nil:
								case key.Name == "Reads":
									r.reads = kv.Value
								case key.Name == "Board":
									r.board = condIdents(kv.Value)["true"]
								}
							}
						}
						for _, el := range n.Elts {
							v := el
							if kv, ok := el.(*ast.KeyValueExpr); ok {
								if key, _ := kv.Key.(*ast.Ident); key != nil && (key.Name == "Reads" || key.Name == "Template") {
									continue
								}
								v = kv.Value
							}
							r.expr = v
							literals = append(literals, r)
						}
					}
					return true
				})
			}
		}
	}

	// A test that is a parameter of its function is the argument at every
	// call of it, and so are the reads declared beside it.
	seen := map[string]bool{}
	for queue := literals; len(queue) > 0; {
		r := queue[0]
		queue = queue[1:]
		roots = append(roots, r)
		if r.fn == nil || r.fn.Recv != nil {
			continue
		}
		names, variadic := condParams(r.fn)
		readsAt := -1
		if id, ok := r.reads.(*ast.Ident); ok {
			for i, n := range names {
				if n == id.Name {
					readsAt = i
				}
			}
		}
		used := condIdents(r.expr)
		for i, n := range names {
			k := r.pkg + "." + r.fn.Name.Name
			key := fmt.Sprintf("%s#%d reads %d %s board %v", k, i, readsAt, r.where, r.board)
			if n == "_" || !used[n] || seen[key] {
				continue
			}
			seen[key] = true
			for _, c := range calls[k] {
				for j, arg := range c.Args {
					if j != i && (!variadic || i != len(names)-1 || j < i) {
						continue
					}
					next := condRoot{pkg: c.pkg, fn: c.fn, expr: arg, reads: r.reads, board: r.board, where: s.at(c)}
					if readsAt >= 0 && readsAt < len(c.Args) {
						next.reads = c.Args[readsAt]
					}
					queue = append(queue, next)
				}
			}
		}
	}
	return roots
}

// condReceiver is the type of the two receivers the tree always names
// the same way, a *Context and the *Game, or "" for any other.
func condReceiver(e ast.Expr) string {
	switch e := e.(type) {
	case *ast.Ident:
		switch e.Name {
		case "ctx":
			return "Context"
		case "g":
			return "Game"
		}
	case *ast.SelectorExpr:
		if e.Sel.Name == "Game" {
			return "Game"
		}
	}
	return ""
}

// condFound is what a condition's test reads, each with the path to it.
type condFound map[string]string

// follow adds what n reads, following what it names.
func (s *condScan) follow(pkg string, n ast.Node, locals map[string]ast.Expr, seen map[string]bool, path string, out condFound) {
	note := func(fact, path string) {
		if _, ok := out[fact]; !ok {
			out[fact] = strings.TrimPrefix(path, " > ")
		}
	}
	visit := func(b condBody) {
		if seen[b.id] {
			return
		}
		seen[b.id] = true
		if b.pkg != "game" {
			s.follow(b.pkg, b.node, nil, seen, path+" > "+b.id, out)
			return
		}
		if b.recv == "Game" && (strings.HasPrefix(b.id, "game.Game.Battlefield") || b.id == "game.Game.PermanentForEffect") {
			note("Battlefield", path+" > "+b.id)
		}
		ast.Inspect(b.node, func(n ast.Node) bool {
			if sel, ok := n.(*ast.SelectorExpr); ok && (sel.Sel.Name == "Life" || sel.Sel.Name == "Hand") {
				note(sel.Sel.Name, path+" > "+b.id)
			}
			return true
		})
	}
	called := map[ast.Expr]bool{}
	ast.Inspect(n, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.CallExpr:
			called[n.Fun] = true
		case *ast.KeyValueExpr:
			// A key is a field name, not a reference.
			s.follow(pkg, n.Value, locals, seen, path, out)
			return false
		case *ast.SelectorExpr:
			if x, ok := n.X.(*ast.Ident); ok && (x.Name == "effects" || x.Name == "game") {
				if f, ok := s.funcs[x.Name+"."+n.Sel.Name]; ok {
					visit(f)
				}
				return false
			}
			switch n.Sel.Name {
			case "Life", "Hand", "Battlefield":
				note(n.Sel.Name, path)
			case "Holds", "Apply":
				// Too many types have one to match it by name.
				if cl, ok := n.X.(*ast.CompositeLit); ok {
					for _, p := range []string{pkg, "effects"} {
						for _, m := range s.meths[p+"."+n.Sel.Name] {
							if m.recv == condTypeName(cl.Type) {
								visit(m)
							}
						}
					}
				}
			default:
				if called[n] {
					for _, p := range []string{pkg, "effects", "game"} {
						for _, m := range s.meths[p+"."+n.Sel.Name] {
							if recv := condReceiver(n.X); recv == "" || recv == m.recv {
								visit(m)
							}
						}
					}
				}
			}
			s.follow(pkg, n.X, locals, seen, path, out)
			return false
		case *ast.Ident:
			if e, ok := locals[n.Name]; ok {
				delete(locals, n.Name)
				s.follow(pkg, e, locals, seen, path, out)
				return true
			}
			if f, ok := s.funcs[pkg+"."+n.Name]; ok {
				visit(f)
			}
		}
		return true
	})
}

// condLocals is the value each local variable of fn is defined with.
func condLocals(fn *ast.FuncDecl) map[string]ast.Expr {
	out := map[string]ast.Expr{}
	if fn == nil || fn.Body == nil {
		return out
	}
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			for i, l := range n.Lhs {
				if id, ok := l.(*ast.Ident); ok && n.Tok == token.DEFINE && len(n.Lhs) == len(n.Rhs) {
					out[id.Name] = n.Rhs[i]
				}
			}
		case *ast.ValueSpec:
			for i, id := range n.Names {
				if i < len(n.Values) {
					out[id.Name] = n.Values[i]
				}
			}
		}
		return true
	})
	return out
}

// undeclared lists every condition that reads what it does not declare.
func (s *condScan) undeclared() (problems []string, roots int) {
	all := s.roots()
	set := map[string]bool{}
	for _, r := range all {
		out := condFound{}
		s.follow(r.pkg, r.expr, condLocals(r.fn), map[string]bool{}, "", out)
		life, hand := false, false
		for name := range condIdents(r.reads) {
			life = life || strings.HasPrefix(name, "Life")
			hand = hand || strings.HasPrefix(name, "Hand")
		}
		via := func(path string) string {
			if path == "" {
				return ""
			}
			return " (through " + path + ")"
		}
		if p, ok := out["Life"]; ok && !life {
			set[r.where+": reads a life total"+via(p)] = true
		}
		if p, ok := out["Hand"]; ok && !hand {
			set[r.where+": reads a hand"+via(p)] = true
		}
		// Declaring players in place of the battlefield means the test
		// may not read the battlefield either.
		if p, ok := out["Battlefield"]; ok && r.reads != nil && !r.board {
			set[r.where+": reads the battlefield besides the players it declares"+via(p)] = true
		}
	}
	for p := range set {
		problems = append(problems, p)
	}
	sort.Strings(problems)
	return problems, len(all)
}

func (s *condScan) addDir(t *testing.T, pkg, dir string) {
	t.Helper()
	es, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range es {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		f, err := parser.ParseFile(s.fset, filepath.Join(dir, e.Name()), nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		s.add(pkg, f)
	}
}

func TestBoardConditionsReadNoLifeTotalOrHand(t *testing.T) {
	s := newCondScan()
	root := effectstest.EffectsDir()
	s.addDir(t, "game", filepath.Join(root, "..", "..", "game"))
	s.addDir(t, "effects", root)
	shards, err := os.ReadDir(filepath.Join(root, "cards"))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range shards {
		if e.IsDir() {
			s.addDir(t, "cards"+e.Name(), filepath.Join(root, "cards", e.Name()))
		}
	}
	problems, roots := s.undeclared()
	if roots < 500 {
		t.Fatalf("found %d condition tests, want hundreds: the scan is broken", roots)
	}
	for _, p := range problems {
		t.Errorf("%s: declare it with CondPlayers or InterveningIfPlayers (for a count, its Reads), or the trigger loses its order prompt (cards/effects/footprint_players.go, #7660)", p)
	}
}

// The scan trips on each way a card file could write the mistake, and on
// none of the ways to write it right.
func TestTheConditionReadScanTripsOnAnUndeclaredRead(t *testing.T) {
	const core = `package effects
type CondBoard struct{ Test func(ctx *Context) bool }
func (c CondBoard) Condition() { CondStep(game.FootprintCondBoard) }
func (c CondBoard) Holds(ctx *Context) bool { return c.Test(ctx) }
type CondPlayers struct{ Reads PlayerReads; Board bool; Test func(ctx *Context) bool }
func (c CondPlayers) Condition() { CondStep(game.FootprintCondPlayers) }
func (c CondPlayers) Holds(ctx *Context) bool { return c.Test(ctx) }
type ForEach struct{ Reads PlayerReads; Count func(ctx *Context) int }
func (c ForEach) footprints() { countRead(c.Reads) }
func countRead(r PlayerReads) { CondStep(game.FootprintCondBoard) }
func IfYou(name string, test func(g, you) bool, t T) T { return Wrap(CondBoard{Test: func(ctx *Context) bool { return test(ctx.Game, ctx.You()) }}, t) }
func IfAll(t T, tests ...When) T { return IfYou("all", func(g, you) bool { return every(tests, g, you) }, t) }
func IfPlayers(name string, reads PlayerReads, test func(g, you) bool, t T) T { return Wrap(CondPlayers{Reads: reads, Test: func(ctx *Context) bool { return test(ctx.Game, ctx.You()) }}, t) }
func LowLife(g, you) bool { return g.PlayerByID(you).Life <= 5 }
func HandCount(g, you) int { return len(g.PlayerByID(you).Hand.Cards) }
func Creatures(g, you) int { return len(g.BattlefieldCardsForEffect()) }
`
	const engine = `package game
func (g *Game) BattlefieldCardsForEffect() []Card { return g.Battlefield.Cards }
func (g *Game) HandSizeForEffect(p ID) int { return g.PlayerByID(p).Hand.Size() }
func (g *Game) LookupCardForEffect(id ID) Card { return g.findEverywhere(id) }
func (g *Game) findEverywhere(id ID) Card { for _, p := range g.Seats { look(p.Hand) } }
`
	for _, c := range []struct {
		name, card, want string
	}{
		{"a literal", `var x = effects.CondBoard{Test: func(ctx *effects.Context) bool { return ctx.Me().Life == 1 }}`, "reads a life total"},
		{"a wrapper's argument", `func init() { reg(effects.IfYou("low", effects.LowLife, t)) }`, "reads a life total (through effects.LowLife)"},
		{"behind a short circuit", `func init() { reg(effects.IfYou("x", func(g, you) bool { return effects.Creatures(g, you) > 3 && effects.HandCount(g, you) == 0 }, t)) }`, "reads a hand"},
		{"a wrapper of a wrapper", `func init() { reg(effects.IfAll(t, board, effects.LowLife)) }`, "reads a life total"},
		{"a local", `func init() { low := func(g, you) bool { return effects.LowLife(g, you) }; reg(effects.IfYou("low", low, t)) }`, "reads a life total"},
		{"a local helper function", `func init() { reg(effects.IfYou("low", low, t)) }; func low(g, you) bool { return effects.LowLife(g, you) }`, "reads a life total"},
		{"an engine accessor", `func init() { reg(effects.IfYou("x", func(g, you) bool { return g.HandSizeForEffect(you) > 6 }, t)) }`, "reads a hand (through game.Game.HandSizeForEffect)"},
		{"a condition type of its own", `type low struct{}; func (low) Condition() { effects.CondStep(game.FootprintCondSource) }; func (low) Holds(ctx *effects.Context) bool { return effects.LowLife(ctx.Game, ctx.You()) }`, "reads a life total"},
		{"a count", `var x = effects.ForEach{Count: func(ctx *effects.Context) int { return effects.HandCount(ctx.Game, ctx.You()) }}`, "reads a hand"},
		{"the wrong fact declared", `func init() { reg(effects.IfPlayers("x", effects.PlayerReads{effects.HandAtMost(you)}, effects.LowLife, t)) }`, "reads a life total"},
		{"the battlefield besides", `var x = effects.CondPlayers{Reads: effects.PlayerReads{effects.LifeAtMost(you)}, Test: func(ctx *effects.Context) bool { return effects.LowLife(ctx.Game, ctx.You()) && effects.Creatures(ctx.Game, ctx.You()) > 0 }}`, "reads the battlefield"},

		{"a board condition", `func init() { reg(effects.IfYou("x", func(g, you) bool { return effects.Creatures(g, you) > 3 }, t)) }`, ""},
		{"a lookup by ID", `func init() { reg(effects.IfYou("x", func(g, you) bool { return g.LookupCardForEffect(id).Tapped }, t)) }`, ""},
		{"declared through the wrapper", `func init() { reg(effects.IfPlayers("low", effects.PlayerReads{effects.LifeAtMost(you)}, effects.LowLife, t)) }`, ""},
		{"declared with the battlefield", `var x = effects.CondPlayers{Reads: effects.PlayerReads{effects.LifeAtMost(you)}, Board: true, Test: func(ctx *effects.Context) bool { return effects.LowLife(ctx.Game, ctx.You()) && effects.Creatures(ctx.Game, ctx.You()) > 0 }}`, ""},
		{"a declared count", `var x = effects.ForEach{Reads: effects.PlayerReads{effects.HandAny(you)}, Count: func(ctx *effects.Context) int { return effects.HandCount(ctx.Game, ctx.You()) }}`, ""},
		{"a life read in the effect", `func init() { reg(effects.IfYou("x", board, effects.On(func(g, item) { gain(g.PlayerByID(item.You).Life) }))) }`, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := newCondScan()
			for pkg, src := range map[string]string{"game": engine, "effects": core, "cards": "package cards\n" + c.card} {
				f, err := parser.ParseFile(s.fset, pkg+".go", src, parser.SkipObjectResolution)
				if err != nil {
					t.Fatal(err)
				}
				s.add(pkg, f)
			}
			got, _ := s.undeclared()
			switch {
			case c.want == "" && len(got) > 0:
				t.Errorf("flagged %q, want nothing", got)
			case c.want != "" && !strings.Contains(strings.Join(got, "\n"), c.want):
				t.Errorf("found %q, want %q", got, c.want)
			}
		})
	}
}
