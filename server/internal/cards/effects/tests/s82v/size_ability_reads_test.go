package testss82v

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
)

// size_ability_reads_test.go: #9603. A card's own size ability (layer 7a, CR
// 604.3) works in every zone, so off the battlefield the engine runs it
// whenever something reads the card's power or toughness
// (Game.PowerAnywhereForEffect, cda_anywhere.go). If that ability reads the
// size of cards in turn, and it can reach its own card, the two go round
// until the process runs out of stack, which nothing can recover from. Old
// Stickfingers did.
//
// So this test reads the source for every size ability that can reach those
// functions, directly or through helpers, and fails unless the file is listed
// in sizeAbilitiesReviewed with the reason it can't come back to itself. An
// ability that only counts cards must use a helper that only counts.
//
// It follows calls by function name, not by type, so a false alarm is
// possible. It does not follow a function value stored in a struct field and
// called through it.

// sizeAbilitiesReviewed is each file whose size ability reads other cards'
// sizes, and why that ends.
var sizeAbilitiesReviewed = map[string]string{
	"sutured_ghoul.go": "it reads the cards exiled with this object, and a Ghoul that has left the battlefield " +
		"is a new object with none (CR 400.7), so nothing it reads can read it back",
	"altar_of_the_wretched.go": "Wretched Bonemass reads the cards used to craft it; the link is dropped when it " +
		"moves, and off the battlefield it shows its front face, which has no size ability",
	"saheelis_lattice.go": "Mastercraft Raptor reads the cards used to craft it, as Wretched Bonemass does",
}

// sizeReadRoots run another card's size ability.
var sizeReadRoots = []string{"cdaAnywhereLocked", "printedVersionLocked", "withPTAnywhereLocked"}

// sizeScanSkips are names the scan does not follow. The first group are
// catalog rows' own functions, called through a field or an interface: by
// name alone, each would stand for every row in the catalog. catalogDef looks
// a row up and runs nothing. A layer pass is skipped because a read inside
// one never starts another (Game.freshForEffectLocked).
var sizeScanSkips = map[string]bool{
	"Apply": true, "AppliesTo": true, "Holds": true, "Effect": true, "Build": true, "Match": true, "OnEvent": true,
	"catalogDef":            true,
	"recomputeLayersLocked": true,
}

type sizeScan struct {
	fset  *token.FileSet
	files []*ast.File
	// uses is, for each function or package variable name, the names its
	// declaration mentions.
	uses map[string]map[string]bool
	// free are the functions and variables of the packages, less the methods.
	free map[string]bool
	// makes are the functions that build a size ability; what a caller hands
	// one is part of the ability.
	makes map[string]bool
}

func (s *sizeScan) add(f *ast.File) {
	s.files = append(s.files, f)
	mention := func(name string, n ast.Node, own map[string]bool) {
		if name == "_" { // a compile-time assertion, not something to call
			return
		}
		if s.uses[name] == nil {
			s.uses[name] = map[string]bool{}
		}
		for m := range mentioned(n) {
			if !own[strings.TrimPrefix(m, "&")] {
				s.uses[name][m] = true
			}
		}
	}
	for _, d := range f.Decls {
		switch d := d.(type) {
		case *ast.FuncDecl:
			if d.Body == nil || d.Name.Name == "init" {
				continue
			}
			mention(d.Name.Name, d.Body, ownNames(d))
			if d.Recv == nil {
				s.free[d.Name.Name] = true
			}
			if buildsSizeAbility(d.Body) {
				s.makes[d.Name.Name] = true
			}
		case *ast.GenDecl:
			for _, sp := range d.Specs {
				if vs, ok := sp.(*ast.ValueSpec); ok && d.Tok == token.VAR {
					for _, id := range vs.Names {
						for _, v := range vs.Values {
							mention(id.Name, v, nil)
						}
						s.free[id.Name] = true
					}
				}
			}
		}
	}
}

// mentioned is what n calls, by bare name ("PowerAnywhereForEffect" for both
// a method and a function), and what it uses without calling, marked with &
// ("&countAndPower"): only a function or variable of the package counts for
// those, so a field or a parameter of the same name is not followed.
func mentioned(n ast.Node) map[string]bool {
	out := map[string]bool{}
	skip := map[*ast.Ident]bool{}
	ast.Inspect(n, func(x ast.Node) bool {
		switch x := x.(type) {
		case *ast.KeyValueExpr:
			if id, ok := x.Key.(*ast.Ident); ok {
				skip[id] = true
			}
		case *ast.CallExpr:
			if f, ok := x.Fun.(*ast.Ident); ok {
				out[f.Name], skip[f] = true, true
			} else if f, ok := x.Fun.(*ast.SelectorExpr); ok {
				out[f.Sel.Name], skip[f.Sel] = true, true
			}
		case *ast.SelectorExpr:
			if pkg, ok := x.X.(*ast.Ident); !ok || pkg.Name != "game" {
				skip[x.Sel] = true
			}
		case *ast.Ident:
			if !skip[x] {
				out["&"+x.Name] = true
			}
		}
		return true
	})
	return out
}

// ownNames is the parameters and variables d declares: a mention of one is
// not a mention of the package's function of that name.
func ownNames(d *ast.FuncDecl) map[string]bool {
	out := map[string]bool{}
	add := func(e ast.Expr) {
		if id, ok := e.(*ast.Ident); ok {
			out[id.Name] = true
		}
	}
	ast.Inspect(d, func(x ast.Node) bool {
		switch x := x.(type) {
		case *ast.Field:
			for _, id := range x.Names {
				add(id)
			}
		case *ast.ValueSpec:
			for _, id := range x.Names {
				add(id)
			}
		case *ast.AssignStmt:
			if x.Tok == token.DEFINE {
				for _, l := range x.Lhs {
					add(l)
				}
			}
		case *ast.RangeStmt:
			add(x.Key)
			add(x.Value)
		}
		return true
	})
	return out
}

// isSizeLiteral reports a StaticAbility literal in layer 7a.
func isSizeLiteral(n ast.Node) bool {
	cl, ok := n.(*ast.CompositeLit)
	if !ok {
		return false
	}
	for _, el := range cl.Elts {
		if kv, ok := el.(*ast.KeyValueExpr); ok {
			if k, ok := kv.Key.(*ast.Ident); ok && k.Name == "SubLayer" && mentioned(kv.Value)["&SubLayer7A_CDA"] {
				return true
			}
		}
	}
	return false
}

// setsSizeLayer reports `s.SubLayer = SubLayer7A_CDA`.
func setsSizeLayer(n ast.Node) bool {
	as, ok := n.(*ast.AssignStmt)
	if !ok {
		return false
	}
	for i, l := range as.Lhs {
		if se, ok := l.(*ast.SelectorExpr); ok && se.Sel.Name == "SubLayer" && i < len(as.Rhs) && mentioned(as.Rhs[i])["&SubLayer7A_CDA"] {
			return true
		}
	}
	return false
}

func buildsSizeAbility(n ast.Node) bool {
	found := false
	ast.Inspect(n, func(x ast.Node) bool {
		found = found || isSizeLiteral(x) || setsSizeLayer(x)
		return !found
	})
	return found
}

// problems is one line for each file with a size ability that reaches a root,
// keyed by file name.
func (s *sizeScan) problems() (found map[string]string, abilities int) {
	next := map[string]string{} // name -> the name it reaches a root through
	for _, r := range sizeReadRoots {
		next[r] = ""
	}
	reached := func(m string) (string, bool) {
		name, value := strings.CutPrefix(m, "&")
		_, ok := next[name]
		return name, ok && !sizeScanSkips[name] && (!value || s.free[name])
	}
	// Spread from the roots until nothing new reaches one; sorted, so a
	// failure names the same path on every run.
	names := make([]string, 0, len(s.uses))
	for n := range s.uses {
		if !sizeScanSkips[n] {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	for grew := true; grew; {
		grew = false
		for _, n := range names {
			if _, done := next[n]; done {
				continue
			}
			for _, m := range sortedNames(s.uses[n]) {
				if via, ok := reached(m); ok {
					next[n], grew = via, true
					break
				}
			}
		}
	}
	found = map[string]string{}
	check := func(where ast.Node, used map[string]bool) {
		abilities++
		pos := s.fset.Position(where.Pos())
		for _, m := range sortedNames(used) {
			name, ok := reached(m)
			if !ok {
				continue
			}
			path := name
			for via := next[name]; via != ""; via = next[via] {
				path += " > " + via
			}
			found[filepath.Base(pos.Filename)] = fmt.Sprintf("line %d reaches %s", pos.Line, path)
			return
		}
	}
	for _, f := range s.files {
		for _, d := range f.Decls {
			locals := map[string]map[string]bool{}
			own := map[string]bool{}
			fd, isFunc := d.(*ast.FuncDecl)
			if isFunc && fd.Body != nil {
				own = ownNames(fd)
				ast.Inspect(fd.Body, func(x ast.Node) bool {
					if as, ok := x.(*ast.AssignStmt); ok && as.Tok == token.DEFINE && len(as.Lhs) == len(as.Rhs) {
						for i, l := range as.Lhs {
							if id, ok := l.(*ast.Ident); ok {
								locals[id.Name] = mentioned(as.Rhs[i])
							}
						}
					}
					return true
				})
			}
			// used is what n mentions, with the function's own variables
			// (`count := func(...) {...}`) read through.
			used := func(n ast.Node) map[string]bool {
				out := mentioned(n)
				for grew := true; grew; {
					grew = false
					for name := range out {
						for m := range locals[strings.TrimPrefix(name, "&")] {
							if !out[m] {
								out[m], grew = true, true
							}
						}
					}
				}
				for m := range out {
					if own[strings.TrimPrefix(m, "&")] {
						delete(out, m)
					}
				}
				return out
			}
			if isFunc && fd.Body != nil && fd.Name.Name != "init" && s.makes[fd.Name.Name] {
				check(fd, used(fd.Body))
				continue
			}
			ast.Inspect(d, func(x ast.Node) bool {
				if isSizeLiteral(x) || setsSizeLayer(x) {
					check(x, used(x))
				}
				if c, ok := x.(*ast.CallExpr); ok && s.makes[calledName(c)] {
					for _, a := range c.Args {
						check(a, used(a))
					}
				}
				return true
			})
		}
	}
	return found, abilities
}

func calledName(c *ast.CallExpr) string {
	switch f := c.Fun.(type) {
	case *ast.Ident:
		return f.Name
	case *ast.SelectorExpr:
		return f.Sel.Name
	}
	return ""
}

func sortedNames(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for n := range m {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

func newSizeScan() *sizeScan {
	return &sizeScan{fset: token.NewFileSet(), uses: map[string]map[string]bool{}, free: map[string]bool{}, makes: map[string]bool{}}
}

func TestSizeAbilitiesDoNotReadOtherCardsSizes(t *testing.T) {
	s := newSizeScan()
	for _, dir := range []string{".", filepath.Join("..", "..", "..", "..", "game")} {
		entries, err := effectstest.FlatReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			if !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
				continue
			}
			f, err := effectstest.FlatParseFile(s.fset, filepath.Join(dir, e.Name()), nil, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			s.add(f)
		}
	}
	found, abilities := s.problems()
	if abilities < 200 {
		t.Errorf("found only %d size abilities; the scan no longer sees them", abilities)
	}
	for _, r := range sizeReadRoots {
		if s.uses[r] == nil {
			t.Errorf("%s is gone from package game; name the function that took its place in sizeReadRoots", r)
		}
	}
	for file, what := range found {
		if sizeAbilitiesReviewed[file] == "" {
			t.Errorf("%s: a power- or toughness-setting ability %s. That runs other cards' size abilities, and one that comes back "+
				"to this card never ends (#9603). To count cards, use a helper that only counts (CreatureCardsInGraveyard); if the ability "+
				"really needs their sizes, show that it can't reach its own card and add the file to sizeAbilitiesReviewed.", file, what)
		}
	}
	for file := range sizeAbilitiesReviewed {
		if found[file] == "" {
			t.Errorf("%s is in sizeAbilitiesReviewed but reads no card's size any more: remove it", file)
		}
	}
}

// The scan sees each way a size ability is written, and leaves counts alone.
func TestSizeAbilityScanSeesEachShape(t *testing.T) {
	const shared = `package p
func cdaAnywhereLocked() {}
func PowerAnywhereForEffect() { cdaAnywhereLocked() }
func countAndPower() (int, int) { PowerAnywhereForEffect(); return 0, 0 }
func countOnly() int { return 0 }
var greatest = func() int { n, _ := countAndPower(); return n }
func SizeOf(n func() int) StaticAbility { return StaticAbility{SubLayer: SubLayer7A_CDA, Apply: func() { n() }} }
`
	for name, tc := range map[string]struct {
		src  string
		want bool
	}{
		"direct":                   {`func init() { R(StaticAbility{SubLayer: game.SubLayer7A_CDA, Apply: func() { g.PowerAnywhereForEffect() }}) }`, true},
		"through a helper":         {`func init() { R(StaticAbility{SubLayer: SubLayer7A_CDA, Apply: func() { countAndPower() }}) }`, true},
		"named function":           {`func init() { R(StaticAbility{SubLayer: SubLayer7A_CDA, Apply: countAndPower}) }`, true},
		"package variable":         {`func init() { R(StaticAbility{SubLayer: SubLayer7A_CDA, Apply: func() { greatest() }}) }`, true},
		"local variable":           {`func init() { f := func() { countAndPower() }; R(StaticAbility{SubLayer: SubLayer7A_CDA, Apply: f}) }`, true},
		"passed to a maker":        {`func init() { R(SizeOf(func() int { n, _ := countAndPower(); return n })) }`, true},
		"layer set later":          {`func f() { s := StaticAbility{Apply: countAndPower}; s.SubLayer = SubLayer7A_CDA }`, true},
		"count only":               {`func init() { R(StaticAbility{SubLayer: SubLayer7A_CDA, Apply: func() { countOnly() }}, SizeOf(countOnly)) }`, false},
		"a field of the same name": {`func init() { R(StaticAbility{SubLayer: SubLayer7A_CDA, Apply: func(countAndPower T) { use(x.greatest, countAndPower) }}) }`, false},
		"another layer":            {`func init() { R(StaticAbility{SubLayer: SubLayer7C_Modify, Apply: func() { countAndPower() }}) }`, false},
	} {
		s := newSizeScan()
		for file, src := range map[string]string{"shared.go": shared, "card.go": "package p\n" + tc.src} {
			f, err := parser.ParseFile(s.fset, file, src, 0)
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			s.add(f)
		}
		found, _ := s.problems()
		if got := found["card.go"] != ""; got != tc.want {
			t.Errorf("%s: flagged %v, want %v (%v)", name, got, tc.want, found)
		}
	}
}
