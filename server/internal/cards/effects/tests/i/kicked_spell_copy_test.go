package testsi

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// CR 707.10: a copy of a permanent spell has the original's additional costs
// and X, and an "enters with" replacement of the token it becomes reads them.
func TestTheTokenOfACopiedSpellEntersWithWhatTheSpellPaidFor(t *testing.T) {
	for _, tc := range []struct {
		name, oracle string
		cast         game.CastSpellParams
		want         int
	}{
		{"Myriad Construct", "f54111c8-9c20-4a73-a7c4-24d216e7de07", game.CastSpellParams{}, 0},
		{"Myriad Construct", "f54111c8-9c20-4a73-a7c4-24d216e7de07", game.CastSpellParams{OptionalCosts: []int{0}}, 3},
		{"Altered Ego", "7c35f3fd-c64e-4944-a4d5-37ce916d23c3", game.CastSpellParams{XValue: 2}, 2},
	} {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
		for range 3 {
			effectstest.B12Permanent(g, opp.ID, "Dual", "Land")
		}
		bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
		id := uuid.New()
		me.Hand.PushTop(game.Card{InstanceID: id, Name: tc.name, TypeLine: "Creature — Construct", OracleID: tc.oracle,
			ManaCost: "{X}{G}", Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
		if err := g.CastSpell(me.ID, id, tc.cast); err != nil {
			t.Fatalf("cast %s: %v", tc.name, err)
		}
		effectstest.CastCatalogSpell(t, g, "Double Major", "Instant", effectstest.OracleDoubleMajor,
			[]game.TargetRef{{Kind: game.TargetCard, ID: id}})
		if tc.cast.XValue > 0 {
			effectstest.ResolveWithCopyChoice(t, g, bear)
		} else {
			effectstest.PassPriorityAroundTable(t, g)
		}
		var tokens, cards int
		for _, c := range g.Battlefield.Cards {
			if c.Controller != me.ID || !c.IsCreature() {
				continue
			}
			if c.IsToken() {
				tokens++
			} else {
				cards++
			}
			if got := c.Counters[game.CounterPlusOne]; got != tc.want {
				t.Errorf("%s (X=%d, costs %v), token=%v: %d +1/+1 counters, want %d", tc.name, tc.cast.XValue, tc.cast.OptionalCosts, c.IsToken(), got, tc.want)
			}
		}
		if tokens != 1 || cards != 1 {
			t.Errorf("%s: %d tokens and %d cards, want one of each", tc.name, tokens, cards)
		}
	}
}
