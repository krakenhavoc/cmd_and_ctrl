package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// top_creature_return_test.go pins Config.PriceTopCreatureReturns
// (#8541, top_creature_return.go): Corpse Dance returns the top creature
// card of the bot's graveyard for the turn, so it is priced by that card
// and declined with none there.

const castCorpseDance = "Cast Corpse Dance"

// corpseDanceWindow is seed 19400012's turn cut down: Corpse Dance in
// hand, three untapped lands, the bot's precombat main, an opponent on 20
// with no creatures, and `yard` in the bot's graveyard (oldest first).
func corpseDanceWindow(t *testing.T, yard ...protocol.CardView) aiseat.Input {
	t.Helper()
	id := cardID(20)
	cd := spell(id, 0, "Corpse Dance", "{2}{B}")
	answers := []string{"combat_grant", "makes_blocker"}
	cd.Purpose = &protocol.PurposeView{Answers: &answers, ReturnsTopCreatureForTurn: true}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(cd), withGraveyard(yard...)), newSeat(1, withLife(20))},
		withBattlefield(manaLands(3, 0, 100)...),
		withTurn(6, 0, "precombat_main"),
	)
	return input(0, v, passMove(0), castMove(t, 0, id, castCorpseDance))
}

func ghalta() protocol.CardView {
	c := graveyardCardView(cardID(41), 0, "Ghalta, Primal Hunger", "Legendary Creature — Dinosaur", "{10}{G}{G}", withPT(12, 12))
	c.Abilities = []string{"trample"}
	return c
}

func noTopCreatureReturns() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.PriceTopCreatureReturns = false })
}

// An empty graveyard: the spell does nothing, so it is not cast. Off, it
// was the flat +0.60 over passing.
func TestCorpseDanceIntoAnEmptyGraveyardIsDeclined(t *testing.T) {
	in := corpseDanceWindow(t)
	if got := pickWith(t, heuristic.New(), in); got == castCorpseDance {
		t.Errorf("cast Corpse Dance with no creature card in the graveyard, want a pass")
	}
	if got := pickWith(t, noTopCreatureReturns(), in); got != castCorpseDance {
		t.Errorf("switch off picks %q, want the old flat cast (the switch is what declines it)", got)
	}
	// A graveyard of spells only is the same.
	spells := corpseDanceWindow(t, graveyardCardView(cardID(42), 0, "Doom Blade", "Instant", "{1}{B}"))
	if got := pickWith(t, heuristic.New(), spells); got == castCorpseDance {
		t.Errorf("cast Corpse Dance over a graveyard of instants, want a pass")
	}
}

// Ghalta on top in the precombat main: a hasty 12/12 trampler swings for
// the turn, so the cast is worth far more than its flat price.
func TestCorpseDancePricesItsTopCreature(t *testing.T) {
	in := corpseDanceWindow(t, ghalta())
	on, off := rankValue(t, heuristic.New(), in, castCorpseDance), rankValue(t, noTopCreatureReturns(), in, castCorpseDance)
	if on <= off+1 {
		t.Errorf("Corpse Dance over Ghalta is %.2f, %.2f with the switch off: want the hasty attack added", on, off)
	}
	if got := pickWith(t, heuristic.New(), in); got != castCorpseDance {
		t.Errorf("with Ghalta on top picks %q, want Corpse Dance", got)
	}
}

// The top creature card is the one returned: a 1/1 put there after
// Ghalta is what comes back, so the cast is priced lower.
func TestCorpseDanceReadsTheTopCreatureNotTheBest(t *testing.T) {
	small := graveyardCardView(cardID(43), 0, "Elvish Mystic", "Creature — Elf Druid", "{G}", withPT(1, 1))
	top := rankValue(t, heuristic.New(), corpseDanceWindow(t, small, ghalta()), castCorpseDance)
	buried := rankValue(t, heuristic.New(), corpseDanceWindow(t, ghalta(), small), castCorpseDance)
	if buried >= top {
		t.Errorf("Ghalta under an Elvish Mystic prices %.2f, Ghalta on top %.2f: want the top card read", buried, top)
	}
}
