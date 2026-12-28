package testsex

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// footprint_conformance_dies_return_entry_8297_test.go — #8297: a
// dies-return's declaration covers the returning card's own "When this
// enters" triggers. The return's real item is read, then the stack is run
// out, so the return and the entry trigger both resolve, and the test fails
// on anything the two did that the return did not declare.

func TestADiesReturnDeclaresItsCardsEntryTriggers8297(t *testing.T) {
	for _, c := range []struct {
		name, body string
		keywords   []string
		power, tgh int
		up, down   int // changes to the controller's and the next player's life
		hand       int
	}{
		{"Kitchen Finks", "persist/return", nil, 3, 2, 2, 0, 0},
		{"Geralf's Messenger", "undying/return", nil, 3, 2, 0, -2, 0},
		{"Elvish Visionary", "undying/return", []string{game.KeywordUndying}, 1, 1, 0, 0, 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			id := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
				InstanceID: uuid.New(), Name: c.name, TypeLine: "Creature", OracleID: effectstest.OracleByName(c.name),
				Power: c.power, Toughness: c.tgh, Keywords: c.keywords, Owner: me.ID, Controller: me.ID,
			})
			effectstest.ToMain(t, g)
			effectstest.KillCreature(t, g, me.ID, id)
			var item *game.StackItem
			for _, it := range g.StackMeta {
				if it != nil && it.Body == c.body {
					item = it
				}
			}
			if item == nil {
				t.Fatalf("no %q item on the stack", c.body)
			}
			var decl game.FootprintDeclaration
			ok := false
			g.WithWriteLock(func() { decl, ok = footprintDeclarationOfSteps(g, item, game.KeyedBodyFootprint(c.body)) })
			if !ok {
				t.Fatal("the check refuses the return")
			}
			before, events := captureConformance(g), len(g.Events)
			for i := 0; !effectstest.StackFullyEmpty(g) || len(g.PendingChoices) > 0; i++ {
				if i > 40 {
					t.Fatal("the stack never settled")
				}
				if len(g.PendingChoices) > 0 {
					ch := g.PendingChoices[0]
					if err := g.ResolvePickTarget(ch.ID, ch.Chooser, game.TargetRef{Kind: game.TargetPlayer, ID: opp.ID}); err != nil {
						t.Fatal(err)
					}
					continue
				}
				if err := g.PassPriority(); err != nil {
					t.Fatal(err)
				}
			}
			after := captureConformance(g)
			// What the stack itself announces, whatever the items do.
			bookkeeping := []game.EventKind{game.EventTrigger, game.EventResolve}
			for _, ev := range g.Events[events:] {
				if !decl.Emits[ev.Kind] && !slices.Contains(bookkeeping, ev.Kind) {
					t.Errorf("emitted %q, which the footprint does not declare", ev.Kind)
				}
			}
			for pid, b := range before.players {
				a := after.players[pid]
				if a.life > b.life && !decl.LifeUp[pid] || a.life < b.life && !decl.LifeDown[pid] {
					t.Errorf("a life total went from %d to %d undeclared", b.life, a.life)
				}
				if len(a.hand) != len(b.hand) && !decl.Cards[pid] {
					t.Error("a hand changed undeclared")
				}
			}
			up := after.players[me.ID].life - before.players[me.ID].life
			down := after.players[opp.ID].life - before.players[opp.ID].life
			hand := len(after.players[me.ID].hand) - len(before.players[me.ID].hand)
			if up != c.up || down != c.down || hand != c.hand {
				t.Errorf("life %+d and %+d, hand %+d, want %+d, %+d and %+d", up, down, hand, c.up, c.down, c.hand)
			}
		})
	}
}

// The registry says which "When this enters" rows may be read before their
// object has entered: only one whose condition is its own entry and no more.
func TestOwnEntryRowOfCatalogRows8297(t *testing.T) {
	want := map[string]game.OwnEntryRowKind{
		"Kitchen Finks":      game.OwnEntryPlain,
		"Elvish Visionary":   game.OwnEntryPlain,
		"Geralf's Messenger": game.OwnEntryTargetsOpponent,
		"Murderous Redcap":   "", // any target
		"Bat Whisperer":      "", // "if an opponent lost life this turn"
		"Solemn Simulacrum":  "", // "you may"
	}
	for _, spec := range effects.All() {
		w, ok := want[spec.Name]
		if !ok {
			continue
		}
		delete(want, spec.Name)
		found := false
		for _, row := range effects.LookupDef(spec.OracleID).Triggered {
			if row.Enters {
				found = true
				if row.OwnEntryRow != w {
					t.Errorf("%s: %q, want %q", spec.Name, row.OwnEntryRow, w)
				}
			}
		}
		if !found {
			t.Errorf("%s has no Enters row", spec.Name)
		}
	}
	for name := range want {
		t.Errorf("%s is not in the catalog", name)
	}
	// A narrower "opponent" is not the plain clause.
	narrow := effects.TargetAnOpponent()
	narrow.MoreLifeThanChooser = true
	row := effects.Targeting(effects.WhenThisEnters("probe", effects.Do(effects.TargetPlayerLosesLife{N: 1})), narrow)
	if got := effects.OwnEntryRowOf(row); got != "" {
		t.Errorf("an opponent with more life than you reads as %q", got)
	}
}
