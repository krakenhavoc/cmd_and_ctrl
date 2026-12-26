package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// enter_reanimate_any_test.go pins Config.EnterReanimateAnyGraveyard
// (#8238, enter_reanimate.go): Necromancy's enters trigger takes a
// creature card from any graveyard, and its cast is priced with the
// best one.

const castNecromancy = "Cast Necromancy"

func drana() protocol.CardView {
	c := graveyardCardView(cardID(41), 1, "Drana, Liberator of Malakir", "Legendary Creature — Vampire Ally", "{1}{B}{B}", withPT(2, 3))
	c.Abilities = []string{"flying", "first strike"}
	return c
}

// necromancyWindow is seed 9292500's window cut down: Necromancy in
// hand, three lands, an opponent's graveyard holding `theirs`, on the
// bot's own turn in `step` (or an opponent's, with mine false).
func necromancyWindow(t *testing.T, mine bool, step string, theirs ...protocol.CardView) aiseat.Input {
	t.Helper()
	id := cardID(20)
	n := spell(id, 0, "Necromancy", "{2}{B}")
	n.TypeLine = "Enchantment"
	n.Purpose = &protocol.PurposeView{EntersReanimates: "creature", EntersReanimatesAnyGraveyard: true, FlashCleanupSacrifice: true}
	active := 0
	if !mine {
		active = 1
	}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(n)), newSeat(1, withGraveyard(theirs...))},
		withBattlefield(manaLands(3, 0, 100)...),
		withTurn(9, active, step),
	)
	return input(0, v, passMove(0), castMove(t, 0, id, castNecromancy))
}

func noAnyGraveyard() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.EnterReanimateAnyGraveyard = false })
}

// Drana in an opponent's graveyard makes the cast worth her, not the
// flat price of a bare enchantment.
func TestNecromancyPricesAnOpponentsCreatureCard(t *testing.T) {
	in := necromancyWindow(t, true, "precombat_main", drana())
	on, off := rankValue(t, heuristic.New(), in, castNecromancy), rankValue(t, noAnyGraveyard(), in, castNecromancy)
	if on <= off+1 {
		t.Errorf("Necromancy over Drana is %.2f, %.2f with the switch off: want her added", on, off)
	}
	empty := necromancyWindow(t, true, "precombat_main")
	idleUncharged := withConfig(func(c *heuristic.Config) { c.ChargeIdleReanimations = false })
	if e := rankValue(t, idleUncharged, empty, castNecromancy); !nearly(e, off) {
		t.Errorf("Necromancy over empty graveyards is %.2f, want the bare %.2f", e, off)
	}
}

// Cast at instant speed it is sacrificed at cleanup with the creature,
// so the return adds nothing there.
func TestNecromancyAtInstantSpeedAddsNoReturn(t *testing.T) {
	in := necromancyWindow(t, false, "end", drana())
	if on, off := rankValue(t, heuristic.New(), in, castNecromancy), rankValue(t, noAnyGraveyard(), in, castNecromancy); !nearly(on, off) {
		t.Errorf("Necromancy in an opponent's end step is %.2f, want %.2f as before", on, off)
	}
}

// A card that reanimates from its controller's graveyard only still
// reads only that one (Phyrexian Delver, #7900).
func TestOwnGraveyardReanimatorIgnoresOpponents(t *testing.T) {
	in := delverWindow(t, 30)
	in.View.Seats[1].Graveyard.Cards = []protocol.CardView{drana()}
	in.View.Seats[1].Graveyard.Count = 1
	if on, off := rankValue(t, heuristic.New(), in, castDelver), rankValue(t, noEnterReanimation(), in, castDelver); !nearly(on, off) {
		t.Errorf("Delver with Drana only in an opponent's graveyard is %.2f, want %.2f", on, off)
	}
}
