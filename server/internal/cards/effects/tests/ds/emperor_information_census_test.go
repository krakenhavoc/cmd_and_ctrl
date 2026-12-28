package testsds

import (
	"bufio"
	"fmt"
	"go/ast"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
)

// rangeCountAllowlist names the functions that still count permanents of
// any controller without asking CR 801.11's question. It may only shrink;
// since #9609 it is empty.
const rangeCountAllowlist = "testdata/range_information_counts.txt"

// TestEmperorBoardCountsAskWhatTheyCanSee is CR 801.11's census (#9490,
// ADR 0250 §3): "If a spell or ability requires information from the
// game, it gets only information from within its controller's range of
// influence." At an Emperor table a count over every controller's
// permanents ("for each creature on the battlefield", "if an opponent
// controls more lands") sees only what is in range, and it does that by
// counting through effects.CountSeenOnBattlefield or by asking
// game.SeesForEffect of each card.
//
// The census reads every non-test file of the effects tree. A loop over
// the battlefield (BattlefieldCardsForEffect() or Battlefield.Cards)
// whose body counts (++ or +=) is a count over the board. It needs no
// range check when it only reads what one player controls: a comparison
// of a card's Controller or Owner, or a ControlledBy call, marks it as
// such. Anything else must ask SeesForEffect, or be listed in
// rangeCountAllowlist. A new one fails; so does a listed one that is gone
// or that asks now, so that the list only shrinks.
//
// The census is a syntactic net, not a proof. A loop that counts in a
// called helper, or that compares a controller for another reason, is
// not seen; the six-seat tests beside it pin the rows that have moved.
func TestEmperorBoardCountsAskWhatTheyCanSee(t *testing.T) {
	found, files := boardCountCensus(t)
	if files < 3000 {
		t.Fatalf("read %d files; the census is not reading the effects tree", files)
	}
	listed := readRangeCountAllowlist(t)
	var problems []string
	for key, n := range found {
		if want := listed[key]; n > want {
			problems = append(problems, fmt.Sprintf("%s: %d loop(s) count every controller's permanents without SeesForEffect (CR 801.11); count through effects.CountSeenOnBattlefield or a viewer-taking helper", key, n-want))
		}
	}
	for key, want := range listed {
		if n := found[key]; n < want {
			problems = append(problems, fmt.Sprintf("%s: listed %d, found %d; take it off %s, the list only shrinks", key, want, n, rangeCountAllowlist))
		}
	}
	sort.Strings(problems)
	for _, p := range problems {
		t.Error(p)
	}
}

// boardCountCensus returns, per "file<TAB>func", how many unranged board
// counts it holds, and how many files it read.
func boardCountCensus(t *testing.T) (map[string]int, int) {
	t.Helper()
	fset := token.NewFileSet()
	entries, err := effectstest.FlatReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	found := map[string]int{}
	files := 0
	for _, e := range entries {
		name := e.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := effectstest.FlatParseFile(fset, filepath.Join(".", name), nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		files++
		for _, d := range f.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Body == nil {
				continue
			}
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				rs, ok := n.(*ast.RangeStmt)
				if !ok || !rangesOverBattlefield(rs.X) || !bodyCounts(rs.Body) {
					return true
				}
				if readsOneController(rs.Body) || mentions(rs.Body, "SeesForEffect", "ControlledBy") {
					return true
				}
				found[name+"\t"+fd.Name.Name]++
				return true
			})
		}
	}
	return found, files
}

func rangesOverBattlefield(x ast.Expr) bool {
	if call, ok := x.(*ast.CallExpr); ok {
		if sel, ok := call.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "BattlefieldCardsForEffect" {
			return true
		}
	}
	if sel, ok := x.(*ast.SelectorExpr); ok && sel.Sel.Name == "Cards" {
		if in, ok := sel.X.(*ast.SelectorExpr); ok && in.Sel.Name == "Battlefield" {
			return true
		}
	}
	return false
}

func bodyCounts(body ast.Node) bool {
	counts := false
	ast.Inspect(body, func(n ast.Node) bool {
		switch v := n.(type) {
		case *ast.IncDecStmt:
			counts = counts || v.Tok == token.INC
		case *ast.AssignStmt:
			counts = counts || v.Tok == token.ADD_ASSIGN
		}
		return !counts
	})
	return counts
}

// readsOneController reports a comparison of a card's Controller or
// Owner: "creatures you control", or a skip of every other player's.
func readsOneController(body ast.Node) bool {
	isCtl := func(e ast.Expr) bool {
		s, ok := e.(*ast.SelectorExpr)
		return ok && (s.Sel.Name == "Controller" || s.Sel.Name == "Owner")
	}
	one := false
	ast.Inspect(body, func(n ast.Node) bool {
		if b, ok := n.(*ast.BinaryExpr); ok && (b.Op == token.EQL || b.Op == token.NEQ) && (isCtl(b.X) || isCtl(b.Y)) {
			one = true
		}
		return !one
	})
	return one
}

func mentions(body ast.Node, names ...string) bool {
	hit := false
	ast.Inspect(body, func(n ast.Node) bool {
		if s, ok := n.(*ast.SelectorExpr); ok {
			for _, name := range names {
				hit = hit || s.Sel.Name == name
			}
		}
		return !hit
	})
	return hit
}

// readRangeCountAllowlist reads "file<TAB>func" lines (a function with
// more than one such loop is listed once per loop); # starts a comment.
func readRangeCountAllowlist(t *testing.T) map[string]int {
	t.Helper()
	f, err := os.Open(rangeCountAllowlist)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	out := map[string]int{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.Count(line, "\t") != 1 {
			t.Fatalf("%s: %q is not file<TAB>func", rangeCountAllowlist, line)
		}
		out[line]++
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}
