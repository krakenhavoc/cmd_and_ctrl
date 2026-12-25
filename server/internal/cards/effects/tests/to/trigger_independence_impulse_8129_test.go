package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_impulse_8129_test.go — #8129: Stella Lee, Wild
// Card's "whenever you cast your second spell each turn, exile the top
// card of your library; until the end of your next turn, you may play
// that card" was a closure with no footprint, so a cast batch holding it
// always asked (17 prompts in the trig49 audit, 7 beside Prowess alone).

const stellaLeeOracle8129 = "8d0da2f9-0e05-4a94-8d42-fd57d06b09ba"

// millOnSecondSpell8129 is a probe: "whenever you cast your second spell
// each turn, mill a card", a footprinted touch of the same library.
const millOnSecondSpell8129 = "test-8129-mill-on-second-spell"

func stellaAndProwess(t *testing.T) (*game.Game, *game.Player) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	effectstest.PushCatalogPermanent(g, me.ID, "Stella Lee, Wild Card", "Legendary Creature — Human Rogue", stellaLeeOracle8129, false)
	effectstest.PushProwessCreature(g, me.ID, "Prowess Monk", 1, 1, "prowess")
	for i := 0; i < 3; i++ {
		effectstest.B02TopOfLibrary(me, "Library Card", "Instant")
	}
	return g, me
}

func exiledBy(g *game.Game, owner *game.Player) int {
	n := 0
	for _, c := range g.Exile.Cards {
		if c.Owner == owner.ID && c.Name == "Library Card" {
			n++
		}
	}
	return n
}

// The second spell: Stella Lee's impulse draw and the Monk's prowess
// touch the library and the Monk, nothing in common.
func TestStellaLeeBesideProwessDoesNotAsk(t *testing.T) {
	g, me := stellaAndProwess(t)
	effectstest.CastNoncreature(t, g)
	effectstest.SettleWithoutPrompts(t, g)
	effectstest.CastNoncreature(t, g)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := exiledBy(g, me); got != 1 {
		t.Errorf("%d cards exiled off the library, want 1", got)
	}
}

// A mill of the same library beside it shows: which card is milled and
// which is exiled to be played depends on the order. The prompt stays.
func TestStellaLeeStillAsksBesideAMillOfTheSameLibrary(t *testing.T) {
	effectstest.RegisterForTest(t, effects.Spec{
		OracleID: millOnSecondSpell8129, Name: "Second Spell Mill Probe",
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, effects.YouCastYourSecondSpellEachTurn, "Second Spell Mill Probe — mill a card",
				effects.Do(effects.MillCards{N: 1})),
		},
	})
	g, me := stellaAndProwess(t)
	effectstest.PushCatalogPermanent(g, me.ID, "Second Spell Mill Probe", "Enchantment", millOnSecondSpell8129, false)
	effectstest.CastNoncreature(t, g)
	effectstest.SettleWithoutPrompts(t, g)
	before := promptsByReason(t, game.TriggerOrderReasonLibrary)
	effectstest.CastNoncreature(t, g)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
		t.Fatal("no prompt, want one")
	}
	if got := promptsByReason(t, game.TriggerOrderReasonLibrary) - before; got != 1 {
		t.Errorf("counted %v under library, want 1", got)
	}
}
