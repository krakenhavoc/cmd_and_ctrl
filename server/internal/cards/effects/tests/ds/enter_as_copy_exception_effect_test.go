package testsds

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// CR 707.9e: "If another copy effect is applied to that object after applying
// the copy effect with that exception, the exception's effect doesn't happen."
// CR 707.9g says the same of a linked "when you do". A Spark Double that chose a
// Grizzly Bears first and entered as an Essence of the Wild is just that Essence.
func TestAnotherCopyEffectUndoesTheExceptionsExtraEffect(t *testing.T) {
	const essence = "9d105f83-583d-438b-8f26-b39e818ed295"
	for _, tc := range []struct {
		name, oracle string
		x            int
		counter      string
	}{
		{"Spark Double", effectstest.OracleSparkDoubl, 0, game.CounterPlusOne},
		{"Altered Ego", "7c35f3fd-c64e-4944-a4d5-37ce916d23c3", 3, game.CounterPlusOne},
		{"Undercover Operative", "0bd57503-b544-45f8-bcd2-f5b2170010f6", 0, "shield"},
		{"Wall of Stolen Identity", "92c58354-e106-402f-8348-6c7cdb67c6df", 0, ""},
	} {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me := g.Seats[g.Turn.ActiveSeat]
		bear := effectstest.B12Push(g, me.ID, "Grizzly Bears", "Creature — Bear", "", 2, 2)
		// Two of them, so that the entry stops to be ordered again after the
		// card's own choice: a restore point that has to remember the exception.
		effectstest.B12Push(g, me.ID, "Essence of the Wild", "Creature — Avatar", essence, 6, 6)
		effectstest.B12Push(g, me.ID, "Essence of the Wild", "Creature — Avatar", essence, 6, 6)
		id := effectstest.HandCardFull(me, tc.name, "Creature — Shapeshifter", "{3}{U}", tc.oracle, nil)
		if err := g.CastSpell(me.ID, id, game.CastSpellParams{XValue: tc.x}); err != nil {
			t.Fatalf("cast %s: %v", tc.name, err)
		}
		chose := false
		for i := 0; i < 32 && (len(g.PendingChoices) > 0 || !effectstest.StackFullyEmpty(g)); i++ {
			if c := effectstest.CopyPrompt(g); c != nil {
				chose = true
				if err := g.ResolveCopyTarget(c.ID, c.Chooser, bear); err != nil {
					t.Fatalf("%s: choose the Bears: %v", tc.name, err)
				}
				continue
			}
			if len(g.PendingChoices) == 0 {
				if err := g.PassPriority(); err != nil {
					t.Fatalf("PassPriority: %v", err)
				}
				continue
			}
			g = effectstest.RestoreRoundTrip(t, g, true)
			c := g.PendingChoices[0]
			// The card's own choice has no label of its own and goes first.
			var order []game.ReplacementEffectID
			for _, r := range c.ReplacementEffectIDs {
				if label, _ := g.ReplacementOptionMetaForEffect(r); label == "" {
					order = append([]game.ReplacementEffectID{r}, order...)
				} else {
					order = append(order, r)
				}
			}
			if err := g.ResolveReplacementOrder(c.ID, c.Chooser, order); err != nil {
				t.Fatalf("%s: order the copies: %v", tc.name, err)
			}
		}
		got, _ := g.LookupCardForEffect(id)
		if !chose || got.Name != "Essence of the Wild" {
			t.Fatalf("%s entered as %q (asked for its own copy: %v)", tc.name, got.Name, chose)
		}
		if n := got.Counters[tc.counter]; n != 0 {
			t.Errorf("%s entered as an Essence of the Wild with %d %s counters from its own exception", tc.name, n, tc.counter)
		}
		if b, _ := g.LookupCardForEffect(bear); b.Tapped {
			t.Errorf("%s's \"when you do\" tapped the creature it didn't copy in the end", tc.name)
		}
	}
}
