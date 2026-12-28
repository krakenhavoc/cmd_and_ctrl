package testsst

import (
	"fmt"
	"go/ast"
	"go/token"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
)

// steps_token_readback_guard_test.go — "create a token, then do something with it"
// may not look for the token on the line after the creation (CR 608.2c).
//
// A creation can stop to ask: Esix, Fractal Bloom before the first tokens of
// your turn, or the order of two token replacements (Chatterfang beside
// Parallel Lives, CR 616.1). The tokens then don't exist until the answer, so
// CreateTokensForEffect returns no IDs, the event log holds no creation, and a
// count of the battlefield misses them. The rest of the text belongs in
//
//   - WithTheTokens, or CreateToken.Then with a registered tail, for text
//     about the tokens themselves (the tail is given every token that entered,
//     a doubler's extra ones too);
//   - a step of its own (Do, ResolveSteps, ModeSteps, RegisterThenSteps) for
//     text that counts or affects the board the tokens are on.
//
// The scan reads the catalog's source and flags, by top-level function:
//
//	result    the IDs CreateTokensForEffect returned are kept or passed on
//	log       created tokens are read back from the event log
//	board     a creation, then a read of the battlefield in the same
//	          sequence of statements (a helper function is read through)
//
// It can't see a step's own parking, so a step that reads the log for a
// creation an earlier step made is flagged and named below as right.

// tokenReadBacksAllowed names every flagged function that is right as it is
// (or that another issue has claimed), and why. TestTokenReadBackAllowList
// fails when an entry is no longer flagged.
//
// Also claimed elsewhere (#9530), though the scan has nothing to flag in them:
// the replacement cards that add tokens, Chatterfang, Peregrin Took, Worldwalker
// Helm, Stridehangar Automaton, Queen Allenal, Donatello, Xorn, Jolene,
// Tippy-Toe, Case of the Pilfered Proof and Quina.
var tokenReadBacksAllowed = map[string]string{
	// The reader itself.
	"batch27_helpers.go:B27TokensCreatedByAfter": "the definition; its callers are flagged one by one",

	// A step reads what an earlier step created. The walk parks between them,
	// so the log is complete, and it lists the real tokens, copies included.
	"angelic_favor.go:init":                                    "a later step than the creation",
	"command_the_stage.go:init":                                "a later step than the creation",
	"face_yourself.go:init":                                    "a later step than the creation",
	"inspired_skypainter_maestros_gift.go:init":                "a later step than the creation",
	"martial_coup.go:init":                                     "a later step than the creation",
	"s82_mom_b14_helpers.go:S82MomB14PutGremlinCounters.Apply": "a later step than the creation (Gimbal, Gremlin Prodigy)",
	"the_cobra_king.go:cobraKingWhenYouDo":                     "a later step than the creation; it asks whether a Cobra Coil was made, so a copy Esix made instead does not count",

	// The later read can't see or miss the new token.
	"druidic_satchel.go:druidicSatchelReveal":        "exclusive arms: each card type revealed runs its own",
	"panther_pounce.go:init":                         "the boost names its target; the Clue isn't it",
	"peacekeeper_avatar.go:peacekeeperAvatarArrests": "the loop reads the next opponent's creatures, and the tokens are your Auras",
	"rat_of_god.go:ratOfGodAmass":                    "each player amasses by their own Rats, counted before their own Army",
	"the_good_time_sleuth.go:goodTimeSleuthManifest": "the face-down creatures are listed before the Blood tokens and named by ID",
	"waiting_in_the_weeds.go:init":                   "each player's Cats are counted by that player's own Forests",
	"will_of_the_mardu.go:init":                      "the loop is over one target player; the damage mode is a later step",
	"you_encounter_a_beholder.go:beholderResultBody": "the free cast reads the hand, not the battlefield",
	"zndrsplts_judgment.go:init":                     "the next player is asked about their own creatures only",

	// Right in what they wait for, but they look for the Fractal or Hydra by
	// name or type, which a copy Esix made instead doesn't have.
	"s82_rpr_b19_helpers.go:RprB19HydraWithXCountersSteps": "claimed elsewhere (#9531): Zaxara, the Exemplary",
	"soc_b15_helpers.go:SocB15PrimoWithLandCounters":       "claimed elsewhere (#9531): Primo, the Unbounded",
	"soc_b19_helpers.go:socB19PutDeadCounters.Apply":       "claimed elsewhere (#9531): Ambitious Augmenter",
	"soc_b19_helpers.go:SocB19PutCountersOnNewTokens":      "claimed elsewhere (#9531): Applied Geometry and the Fractal cards",
	"soc_b8_helpers.go:socB8PutCountersOnNewFractals":      "claimed elsewhere (#9531): the Fractal cards",
}

var (
	trbCreateLit  = regexp.MustCompile(`^(CreateToken|CreateTokens|CreateXByX|CreateRole)[A-Za-z]*$`)
	trbCreateCall = regexp.MustCompile(`^(CreateToken|MakeToken|Investigate|Amass|Populate|Incubate)[A-Za-z]*$`)
)

// trbFacts is what a piece of source does.
type trbFacts struct{ creates, reads bool }

func (a *trbFacts) merge(b trbFacts) {
	a.creates = a.creates || b.creates
	a.reads = a.reads || b.reads
}

type trbScanner struct {
	fset  *token.FileSet
	funcs map[string]*ast.FuncDecl // package functions, by name
	apply map[string]*ast.FuncDecl // the Apply method of each primitive
	memo  map[string]trbFacts
	busy  map[string]bool
	found map[string][]string // "file.go:func" to what was flagged there
}

func newTrbScanner(files map[string]*ast.File, fset *token.FileSet) *trbScanner {
	s := &trbScanner{fset: fset, funcs: map[string]*ast.FuncDecl{}, apply: map[string]*ast.FuncDecl{},
		memo: map[string]trbFacts{}, busy: map[string]bool{}, found: map[string][]string{}}
	for _, f := range files {
		for _, d := range f.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Body == nil {
				continue
			}
			if fd.Recv == nil {
				s.funcs[fd.Name.Name] = fd
			} else if fd.Name.Name == "Apply" {
				s.apply[trbReceiver(fd)] = fd
			}
		}
	}
	return s
}

func trbReceiver(fd *ast.FuncDecl) string {
	rt := fd.Recv.List[0].Type
	if star, ok := rt.(*ast.StarExpr); ok {
		rt = star.X
	}
	if id, ok := rt.(*ast.Ident); ok {
		return id.Name
	}
	return ""
}

// ofDecl is the facts of a named function or primitive, followed once.
func (s *trbScanner) ofDecl(key string, d *ast.FuncDecl) trbFacts {
	if d == nil || s.busy[key] {
		return trbFacts{}
	}
	if f, ok := s.memo[key]; ok {
		return f
	}
	s.busy[key] = true
	f := s.of(d.Body, false)
	delete(s.busy, key)
	s.memo[key] = f
	return f
}

// of is what running n does. A nested func literal is not part of it: it runs
// later, after its own prompt. A Match field is a read only at the statement
// that carries it (a primitive's own Match is behind its Apply).
func (s *trbScanner) of(n ast.Node, own bool) trbFacts {
	var f trbFacts
	ast.Inspect(n, func(x ast.Node) bool {
		switch x := x.(type) {
		case *ast.FuncLit:
			return false
		case *ast.SelectorExpr:
			if x.Sel.Name == "BattlefieldCardsForEffect" {
				f.reads = true
			}
			if in, ok := x.X.(*ast.SelectorExpr); ok && x.Sel.Name == "Cards" && in.Sel.Name == "Battlefield" {
				f.reads = true
			}
		case *ast.KeyValueExpr:
			if id, ok := x.Key.(*ast.Ident); ok && own && id.Name == "Match" {
				f.reads = true
			}
		case *ast.CallExpr:
			name := trbCallee(x)
			if sel, ok := x.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Apply" {
				r := receiverTypeName(sel.X)
				if trbCreateLit.MatchString(r) {
					f.creates = true
				} else {
					f.merge(s.ofDecl(r+".Apply", s.apply[r]))
				}
				return true
			}
			// "Is this still that object" is not a look for a new token.
			if name == "OnBattlefield" || name == "SourceIsNewObject" {
				return true
			}
			if _, method := x.Fun.(*ast.SelectorExpr); method && trbCreateCall.MatchString(name) {
				f.creates = true
			} else if !method {
				f.merge(s.ofDecl(name, s.funcs[name]))
			}
		}
		return true
	})
	return f
}

func trbCallee(c *ast.CallExpr) string {
	switch fn := c.Fun.(type) {
	case *ast.Ident:
		return fn.Name
	case *ast.SelectorExpr:
		return fn.Sel.Name
	}
	return ""
}

func (s *trbScanner) flag(key, rule string, n ast.Node) {
	s.found[key] = append(s.found[key], fmt.Sprintf("%s at L%d", rule, s.fset.Position(n.Pos()).Line))
}

// sequence flags a creation in list that a later statement, of list or of
// what runs after it, follows with a read of the battlefield.
func (s *trbScanner) sequence(key string, list, after []ast.Stmt) {
	for i, st := range list {
		if !s.of(st, true).creates {
			continue
		}
		rest := append(append([]ast.Stmt{}, list[i+1:]...), after...)
		var blocks [][]ast.Stmt
		switch x := st.(type) {
		case *ast.ReturnStmt:
			continue
		case *ast.IfStmt:
			if x.Init == nil || !s.of(x.Init, true).creates {
				blocks = append(blocks, x.Body.List)
				switch e := x.Else.(type) {
				case *ast.BlockStmt:
					blocks = append(blocks, e.List)
				case *ast.IfStmt:
					blocks = append(blocks, []ast.Stmt{e})
				}
			}
		case *ast.ForStmt:
			blocks = [][]ast.Stmt{x.Body.List}
			rest = append(append([]ast.Stmt{}, x.Body.List...), rest...)
		case *ast.RangeStmt:
			blocks = [][]ast.Stmt{x.Body.List}
			rest = append(append([]ast.Stmt{}, x.Body.List...), rest...)
		case *ast.SwitchStmt:
			for _, c := range x.Body.List {
				blocks = append(blocks, c.(*ast.CaseClause).Body)
			}
		case *ast.BlockStmt:
			blocks = [][]ast.Stmt{x.List}
		}
		if blocks != nil {
			for _, b := range blocks {
				s.sequence(key, b, rest)
			}
			continue
		}
		for _, r := range rest {
			if s.of(r, true).reads {
				s.flag(key, fmt.Sprintf("board: created at L%d, read", s.fset.Position(st.Pos()).Line), r)
				break
			}
		}
	}
}

// file scans one source file.
func (s *trbScanner) file(name string, f *ast.File) {
	for _, d := range f.Decls {
		key := name + ":var"
		if fd, ok := d.(*ast.FuncDecl); ok {
			key = name + ":" + fd.Name.Name
			if fd.Recv != nil {
				key = name + ":" + trbReceiver(fd) + "." + fd.Name.Name
			}
		} else if gd, ok := d.(*ast.GenDecl); ok && len(gd.Specs) > 0 {
			if vs, ok := gd.Specs[0].(*ast.ValueSpec); ok {
				key = name + ":" + vs.Names[0].Name
			}
		}
		loops := 0
		var stack []ast.Node
		ast.Inspect(d, func(n ast.Node) bool {
			if n == nil {
				switch stack[len(stack)-1].(type) {
				case *ast.ForStmt, *ast.RangeStmt:
					loops--
				}
				stack = stack[:len(stack)-1]
				return true
			}
			stack = append(stack, n)
			switch x := n.(type) {
			case *ast.ForStmt, *ast.RangeStmt:
				loops++
			case *ast.FuncDecl:
				if x.Body != nil {
					s.sequence(key, x.Body.List, nil)
				}
			case *ast.FuncLit:
				s.sequence(key, x.Body.List, nil)
			case *ast.BinaryExpr:
				if x.Op == token.EQL && loops > 0 && (trbIsCreatedKind(x.X) || trbIsCreatedKind(x.Y)) {
					s.flag(key, "log", x)
				}
			case *ast.CallExpr:
				switch trbCallee(x) {
				case "B27TokensCreatedByAfter":
					s.flag(key, "log", x)
				case "CreateTokensForEffect":
					if as, ok := stack[len(stack)-2].(*ast.AssignStmt); ok {
						if id, ok := as.Lhs[0].(*ast.Ident); ok && id.Name == "_" {
							return true
						}
					}
					s.flag(key, "result", x)
				}
			}
			return true
		})
	}
}

func trbIsCreatedKind(e ast.Expr) bool {
	sel, ok := e.(*ast.SelectorExpr)
	return ok && sel.Sel.Name == "EventTokenCreated"
}

// scanTokenReadBacks scans the catalog's source, with extra files added.
func scanTokenReadBacks(t *testing.T, extra map[string]string) map[string][]string {
	t.Helper()
	fset := token.NewFileSet()
	names, err := effectstest.FlatGlob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]*ast.File{}
	for _, n := range names {
		if strings.HasSuffix(n, "_test.go") {
			continue
		}
		f, err := effectstest.FlatParseFile(fset, n, nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", n, err)
		}
		files[n] = f
	}
	for n, src := range extra {
		f, err := effectstest.FlatParseFile(fset, n, src, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", n, err)
		}
		files[n] = f
	}
	s := newTrbScanner(files, fset)
	for n, f := range files {
		s.file(n, f)
	}
	return s.found
}

func TestNoCatalogBodyReadsItsNewTokensBack(t *testing.T) {
	found := scanTokenReadBacks(t, nil)
	keys := make([]string, 0, len(found))
	for k := range found {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if tokenReadBacksAllowed[k] == "" {
			t.Errorf("%s looks for the tokens it created on the next line (%s): they may not exist yet. Use WithTheTokens, CreateToken.Then with a CardTail, or a step of its own (docs/adding-cards.md, CR 608.2c); if it is right as it is, name it in tokenReadBacksAllowed with the reason",
				k, strings.Join(found[k], "; "))
		}
	}
}

func TestTokenReadBackAllowList(t *testing.T) {
	found := scanTokenReadBacks(t, nil)
	for k, why := range tokenReadBacksAllowed {
		if why == "" {
			t.Errorf("%s is allowed without a reason", k)
		}
		if len(found[k]) == 0 {
			t.Errorf("%s is allowed (%s) but the scan no longer flags it: remove it", k, why)
		}
	}
}

// The scan still catches each way of reading the tokens back.
func TestTokenReadBackScanCatchesEachShape(t *testing.T) {
	const head = "package effects\n"
	shapes := map[string]struct{ rule, src string }{
		"zz_result.go": {"result", `func zzResult(ctx *Context) error {
			ids, err := ctx.Game.CreateTokensForEffect(ctx.Controller(), Token{}, 1, Opts{})
			for _, id := range ids { ctx.Game.ExileForEffect(id) }
			return err
		}`},
		"zz_passed.go": {"result", `func zzPassed(ctx *Context) ([]ID, error) {
			return ctx.Game.CreateTokensForEffect(ctx.Controller(), Token{}, 1, Opts{})
		}`},
		"zz_log.go": {"log", `func zzLog(ctx *Context) error {
			for _, ev := range ctx.Game.Events {
				if ev.Kind == game.EventTokenCreated { return nil }
			}
			return nil
		}`},
		"zz_cursor.go": {"log", `func zzCursor(ctx *Context) error {
			for range B27TokensCreatedByAfter(ctx.Game, ctx.Controller(), 0) {}
			return nil
		}`},
		"zz_board.go": {"board", `func zzBoard(ctx *Context) error {
			if err := (CreateToken{N: 1}).Apply(ctx); err != nil { return err }
			return GainLife{Amount: CreaturesControlledBy(ctx.Game, ctx.Controller())}.Apply(ctx)
		}`},
		"zz_match.go": {"board", `func zzMatch(ctx *Context) error {
			if ctx.X() > 0 {
				if err := (CreateToken{N: 1}).Apply(ctx); err != nil { return err }
			}
			return BoostUntilEOT{Match: Creature(), Power: 1}.Apply(ctx)
		}`},
		"zz_steps.go": {"", `func zzSteps() Effect {
			return Do(CreateToken{N: 1}, Instruction(func(ctx *Context) error {
				return BoostUntilEOT{Match: Creature(), Power: 1}.Apply(ctx)
			}))
		}`},
	}
	extra := map[string]string{}
	for name, s := range shapes {
		extra[name] = head + s.src
	}
	found := scanTokenReadBacks(t, extra)
	for name, s := range shapes {
		var got string
		for k, hits := range found {
			if strings.HasPrefix(k, name+":") {
				got += strings.Join(hits, "; ")
			}
		}
		if s.rule == "" && got != "" || !strings.HasPrefix(got, s.rule) || s.rule != "" && got == "" {
			t.Errorf("%s: flagged %q, want rule %q", name, got, s.rule)
		}
	}
}
