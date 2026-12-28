package testscr

import (
	"fmt"
	"go/ast"
	"go/token"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// dies_tokens_census_test.go — #8834. A "when this creature dies" row that
// makes tokens for its controller says so (Purpose.Fires self_dies and what
// it makes), or the bot prices killing the creature as if nothing came back
// (heuristic/victim_dies.go, sweep_aftermath.go). TestDiesRowsDeclareTheirTokens
// reads the source and finds a row that says nothing; TestDeclaredDeathTokensAreMade
// kills each creature that says something and counts what it left.

// diesTokensUndeclared is the card files with a WhenThisDies row that
// makes tokens and declares none, and why a Purpose can't say it.
var diesTokensUndeclared = map[string]string{
	"antique_collector.go":          "a Clue only if you shuffle it into its owner's library, and other creatures get the ability",
	"assemble_the_rank_and_vile.go": "a Zombie only if {B} is paid, and other creatures have the ability",
	"dripping_tongue_zubera.go":     "counts the Zuberas that died this turn",
	"edge_rover.go":                 "each player gets a Lander, not its controller alone",
	"eumidian_hatchery.go":          "counts hatchling counters only; TokensCounted source_counters counts every kind",
	"grakmaw_skyclave_ravager.go":   "one Hydra whose size is its counters",
	"hallowed_spiritkeeper.go":      "counts creature cards in the graveyard",
	"high_marshal_arguel.go":        "only with two named permanents",
	"impressive_rat.go":             "a Clue each time the target land becomes tapped, none when it dies",
	"jotun_owl_keeper.go":           "counts age counters only; TokensCounted source_counters counts every kind",
	"krovod_haunch.go":              "two Dogs only if {1}{W} is paid",
	"mister_gutsy.go":               "a counted number of Junk, and TokensCounted is for creature tokens",
	"not_dead_after_all.go":         "a Role on the creature it brings back, when it comes back",
	"penumbra_umbra.go":             "a copy of the enchanted creature, so its size varies",
	"protective_parents.go":         "a Role on up to one target creature, when there is one",
	"seed_guardian.go":              "one token whose size is the creature cards in the graveyard",
	"specimen_collector.go":         "a copy of a target token, when there is one",
	"tangled_colony.go":             "counts the damage dealt to it this turn",
	"tobias_doomed_conqueror.go":    "counts nontoken creatures that died this turn",
	"wanted_scoundrels.go":          "an opponent gets the Treasures",
}

// makesToken reports whether n, or a function or registered tail of the same
// file it names, makes a token: a primitive or helper whose name says so.
func makesToken(n ast.Node, funcs map[string]ast.Node, seen map[string]bool) bool {
	found := false
	ast.Inspect(n, func(n ast.Node) bool {
		var name string
		switch x := n.(type) {
		case *ast.Ident:
			name = x.Name
		case *ast.SelectorExpr:
			name = x.Sel.Name
		}
		if name == "" || name == "IsToken" {
			return !found
		}
		if strings.HasPrefix(name, "CreateToken") || strings.HasPrefix(name, "Investigate") || strings.HasPrefix(name, "CreateRole") ||
			strings.Contains(name, "Token") && (strings.HasSuffix(name, "Token") || strings.HasSuffix(name, "ForEachCreatureDied") || strings.Contains(name, "TokensEqual")) {
			found = true
		}
		if f := funcs[name]; f != nil && !seen[name] {
			seen[name] = true
			found = found || makesToken(f, funcs, seen)
		}
		return !found
	})
	return found
}

func TestDiesRowsDeclareTheirTokens(t *testing.T) {
	files := effectstest.ParseCatalogSources(t, token.NewFileSet())
	rows := 0
	used := map[string]bool{}
	var findings []string
	for name, file := range files {
		funcs := map[string]ast.Node{}
		for _, d := range file.Decls {
			switch d := d.(type) {
			case *ast.FuncDecl:
				if d.Recv == nil && d.Body != nil && d.Name.Name != "init" {
					funcs[d.Name.Name] = d.Body
				}
			case *ast.GenDecl:
				// The rest of an effect after an entry is a tail in a var.
				for _, sp := range d.Specs {
					if v, ok := sp.(*ast.ValueSpec); ok && len(v.Names) == 1 && len(v.Values) == 1 {
						if call, ok := v.Values[0].(*ast.CallExpr); ok {
							funcs[v.Names[0].Name] = call
						}
					}
				}
			}
		}
		// declared holds the calls inside a TriggerWithPurpose that says
		// self_dies: the row it wraps.
		declared := map[ast.Node]bool{}
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			id, ok := call.Fun.(*ast.Ident)
			if !ok {
				return true
			}
			switch id.Name {
			case "TriggerWithPurpose":
				if len(call.Args) == 2 && mentions(call.Args[1], "FiresSelfDies") {
					ast.Inspect(call.Args[0], func(m ast.Node) bool {
						declared[m] = m != nil
						return true
					})
				}
			case "WhenThisDies", "WhenThisEntersOrDies":
				if len(call.Args) < 2 || !makesToken(call.Args[1], funcs, map[string]bool{}) {
					return true
				}
				rows++
				why := diesTokensUndeclared[name]
				switch {
				case declared[call]:
				case why != "":
					used[name] = true
				default:
					findings = append(findings, name)
				}
			}
			return true
		})
	}
	if rows < 100 {
		t.Fatalf("found %d dies rows that make tokens; the scan no longer sees them", rows)
	}
	for name := range diesTokensUndeclared {
		if !used[name] {
			t.Errorf("diesTokensUndeclared lists %s, which has no undeclared dies row that makes tokens: take it off", name)
		}
	}
	sort.Strings(findings)
	if len(findings) > 0 {
		t.Errorf("these dies rows make tokens and declare no Purpose{Fires: FiresSelfDies, …} (#8834): wrap the row in TriggerWithPurpose, or say in diesTokensUndeclared why it can't be declared:\n  %s", strings.Join(findings, "\n  "))
	}
}

func mentions(n ast.Node, name string) bool {
	found := false
	ast.Inspect(n, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && id.Name == name {
			found = true
		}
		return !found
	})
	return found
}

// Each creature that declares what its death makes leaves exactly that:
// it is put onto the battlefield with two +1/+1 counters as a 3/3, dies, and
// the tokens its controller has afterwards are counted.
func TestDeclaredDeathTokensAreMade(t *testing.T) {
	checked := 0
	for _, s := range effects.All() {
		var want *game.Purpose
		rows := 0
		for i := range s.Triggered {
			p := &s.Triggered[i].Purpose
			if p.Fires == game.FiresSelfDies && (p.Tokens > 0 || p.TokensCounted != "") {
				want = p
				rows++
			}
		}
		if rows != 1 {
			continue
		}
		checked++
		t.Run(s.Name, func(t *testing.T) {
			made := tokensOnDeath(t, s)
			creatures, total := 0, len(made)
			for _, c := range made {
				if !c.IsCreature() {
					continue
				}
				creatures++
				if want.CreatureTokenToughness > 0 && (c.Power != want.CreatureTokenPower || c.Toughness != want.CreatureTokenToughness) {
					t.Errorf("made a %d/%d %s, declares %d/%d", c.Power, c.Toughness, c.Name, want.CreatureTokenPower, want.CreatureTokenToughness)
				}
				for _, k := range strings.Split(want.CreatureTokenKeywords, ",") {
					if k != "" && !slices.Contains(c.Keywords, k) {
						t.Errorf("%s has keywords %v, declares %q", c.Name, c.Keywords, want.CreatureTokenKeywords)
					}
				}
			}
			wantTotal, wantCreatures := want.Tokens, want.CreatureTokens
			switch want.TokensCounted {
			case game.TokenCountSourcePlusOneCounters, game.TokenCountSourceCounters:
				wantTotal, wantCreatures = 2, 2
			case game.TokenCountSourcePower:
				wantTotal, wantCreatures = 5, 5
			}
			if total != wantTotal || creatures != wantCreatures {
				t.Errorf("its death made %d tokens, %d of them creatures: %s; declares %d and %d", total, creatures, names(made), wantTotal, wantCreatures)
			}
		})
	}
	if checked < 100 {
		t.Errorf("checked %d cards, want at least 100", checked)
	}
}

func names(cs []game.Card) string {
	var out []string
	for _, c := range cs {
		out = append(out, fmt.Sprintf("%s (%s)", c.Name, c.TypeLine))
	}
	return strings.Join(out, ", ")
}

// tokensOnDeath kills a 3/3 of s with two +1/+1 counters and returns the
// tokens its controller has once the stack is empty, or, when that made
// none, at the next end step.
func tokensOnDeath(t *testing.T, s effects.Spec) []game.Card {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0].ID
	id := effectstest.PushDiesCreatureForTest(g, me, s.Name, s.OracleID, "Creature — Test", 3, 3)
	if err := g.AddCounter(id, "+1/+1", 2); err != nil {
		t.Fatal(err)
	}
	effectstest.B25Destroy(g, id)
	g.RunStateChecksForTest()
	mine := func() (out []game.Card) {
		for _, c := range g.Battlefield.Cards {
			if c.IsToken() && c.Controller == me {
				out = append(out, c)
			}
		}
		return out
	}
	for range 80 {
		if c := effectstest.LatestTriggerPrompt(g, me); c != nil {
			if err := g.ResolveTriggerPrompt(c.ID, me, true); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if effectstest.LatestChoiceOfKind(g, game.PendingChoiceTriggerOrder) != nil && effectstest.AnswerAnyTriggerOrderPrompt(t, g, me) {
			continue
		}
		if p := effectstest.LatestChoiceOfKind(g, game.PendingChoiceScry); p != nil {
			effectstest.AnswerScryKeepAll(t, g, p.Chooser)
			continue
		}
		if p := effectstest.LatestPickTarget(g, me); p != nil {
			ref := game.TargetRef{Kind: game.TargetPlayer}
			if len(p.PickTargetPlayers) > 0 {
				ref.ID = p.PickTargetPlayers[0]
			} else if len(p.PickTargetCards) > 0 {
				ref = game.TargetRef{Kind: game.TargetCard, ID: p.PickTargetCards[0]}
			}
			if err := g.ResolvePickTargets(p.ID, me, []game.TargetRef{ref}); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if effectstest.StackFullyEmpty(g) && (len(mine()) > 0 || g.Turn.Step == game.StepEnd) {
			break
		}
		if err := g.PassPriority(); err != nil {
			var kinds []string
			for _, c := range g.PendingChoices {
				kinds = append(kinds, fmt.Sprint(c.Kind, " ", c.Reason))
			}
			t.Fatalf("PassPriority: %v; open: %v", err, kinds)
		}
	}
	return mine()
}
