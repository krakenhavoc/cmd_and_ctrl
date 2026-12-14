package botarena

import (
	"go/ast"
	"go/parser"
	"go/token"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/rules"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestEveryHeuristicVariantChangesTheConfig seats every arena variant
// declared in arena.go and checks that the heuristic it seats is not
// today's DefaultConfig. A variant whose case in newSeat built a Config
// and forgot `opt.Heuristic = &h` seated today's heuristic under another
// name, and a head-to-head against it measured nothing:
// `heuristic-tutorweight1` (#6576) and `heuristic-nothreatdamage` (#6578)
// did, until #3615's choices pass round 2.
func TestEveryHeuristicVariantChangesTheConfig(t *testing.T) {
	f, err := parser.ParseFile(token.NewFileSet(), "arena.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var variants []string
	for _, d := range f.Decls {
		gd, ok := d.(*ast.GenDecl)
		if !ok || gd.Tok != token.CONST {
			continue
		}
		for _, s := range gd.Specs {
			vs := s.(*ast.ValueSpec)
			for i, n := range vs.Names {
				if !strings.HasPrefix(n.Name, "Variant") || i >= len(vs.Values) {
					continue
				}
				if lit, ok := vs.Values[i].(*ast.BasicLit); ok && lit.Kind == token.STRING {
					v, _ := strconv.Unquote(lit.Value)
					variants = append(variants, v)
				}
			}
		}
	}
	if len(variants) < 30 {
		t.Fatalf("found %d Variant constants in arena.go; the parse is wrong", len(variants))
	}
	def := heuristic.DefaultConfig()
	for _, v := range variants {
		if v == VariantPinned {
			continue // a frozen copy of the code, not a Config
		}
		if !knownVariant(v) {
			t.Errorf("variant %q is declared but knownVariant does not accept it", v)
			continue
		}
		pol, _, err := newSeat(Config{}, SeatSpec{Tier: tiers.Heuristic, Variant: v}, 1, 0)
		if err != nil {
			t.Errorf("%s: %v", v, err)
			continue
		}
		f, ok := pol.(*rules.Filter)
		if !ok {
			t.Errorf("%s: seated %T, want the Layer A filter around the heuristic", v, pol)
			continue
		}
		h, ok := f.Inner.(*heuristic.Policy)
		if !ok {
			t.Errorf("%s: the filter wraps %T, want *heuristic.Policy", v, f.Inner)
			continue
		}
		if reflect.DeepEqual(h.Config(), def) {
			t.Errorf("heuristic-%s seats today's DefaultConfig: its case in newSeat never sets opt.Heuristic", v)
		}
	}
}
