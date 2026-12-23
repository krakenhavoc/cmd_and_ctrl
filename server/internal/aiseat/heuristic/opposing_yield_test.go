package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// opposing_yield_test.go covers Config.PriceOpposingYield (#6719): an
// opposing engine is priced, as a removal target, with what its declared
// firing rows yield its controller.

func noOpposingYield() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.PriceOpposingYield = false
	return heuristic.NewWithConfig(c)
}

// Sheoldred, the Apocalypse's opponent row: each card an opponent draws
// costs them 2 life.
func sheoldredOnTable(id string, controller int) protocol.CardView {
	c := creature(id, controller, "Sheoldred, the Apocalypse", 4, 5, keywords("deathtouch"))
	c.TypeLine = "Legendary Creature — Phyrexian Praetor"
	c.ManaCost = "{2}{B}{B}"
	c.AbilityRows = []protocol.AbilityRowView{{
		Kind: "triggered", Label: "Whenever an opponent draws a card, they lose 2 life.",
		Purpose: &protocol.PurposeView{Fires: "opponent_draw", DrawerLosesLife: 2},
	}}
	return c
}

// A spot removal takes the Sheoldred that drains every opponent's draw
// over a bigger body with nothing declared.
func TestRemovalCountsSheoldredsDrain(t *testing.T) {
	kill := spell(cardID(1), 0, "Murder", "{1}{B}{B}")
	big := creature(cardID(31), 1, "Colossal Dreadmaw", 6, 6, keywords("trample"))
	bf := append(lands(3), sheoldredOnTable(cardID(40), 1), big)
	v := newView([]protocol.PlayerView{
		newSeat(0, withHand(kill)), newSeat(1, withHandCount(3)), newSeat(2, withHandCount(3)), newSeat(3, withHandCount(3)),
	}, withBattlefield(bf...), withTurn(9, 0, "precombat_main"))
	in := input(0, v, passMove(0),
		castMove(t, 0, kill.InstanceID, "Cast Murder targeting Sheoldred", cardTarget(cardID(40))),
		castMove(t, 0, kill.InstanceID, "Cast Murder targeting Colossal Dreadmaw", cardTarget(cardID(31))))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Murder targeting Sheoldred" {
		t.Errorf("chose %q, want Sheoldred", got)
	}
	if got := chose(t, in, decide(t, noOpposingYield(), in)); got == "Cast Murder targeting Sheoldred" {
		t.Errorf("with PriceOpposingYield off it chose %q; the test no longer shows the difference", got)
	}
}

// The yield is an opponent's only: the bot's own Sheoldred is not a
// better target for its own removal.
func TestOpposingYieldIsNotOurOwn(t *testing.T) {
	kill := spell(cardID(1), 0, "Murder", "{1}{B}{B}")
	big := creature(cardID(31), 1, "Colossal Dreadmaw", 6, 6, keywords("trample"))
	bf := append(lands(3), sheoldredOnTable(cardID(40), 0), big)
	v := newView([]protocol.PlayerView{
		newSeat(0, withHand(kill)), newSeat(1, withHandCount(3)), newSeat(2, withHandCount(3)), newSeat(3, withHandCount(3)),
	}, withBattlefield(bf...), withTurn(9, 0, "precombat_main"))
	in := input(0, v, passMove(0),
		castMove(t, 0, kill.InstanceID, "Cast Murder targeting Sheoldred", cardTarget(cardID(40))),
		castMove(t, 0, kill.InstanceID, "Cast Murder targeting Colossal Dreadmaw", cardTarget(cardID(31))))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == "Cast Murder targeting Sheoldred" {
		t.Errorf("chose %q, its own Sheoldred", got)
	}
}

// A "whenever you attack" payoff yields only when its controller has a
// creature to attack with, not when somebody else does. Both targets are
// one seat's: the draw at each upkeep is the better pick until that seat
// has a creature, then the bigger draw on attacks is.
func TestOpposingYieldCountsAttacksOnlyBesideItsControllersCreature(t *testing.T) {
	kill := spell(cardID(1), 0, "Vindicate", "{1}{W}{B}")
	engine := func(id, name, fires string, draws int) protocol.CardView {
		return enchantment(id, 1, name, "{3}", func(c *protocol.CardView) {
			c.AbilityRows = []protocol.AbilityRowView{{
				Kind: "triggered", Label: name,
				Purpose: &protocol.PurposeView{Fires: fires, Draws: draws},
			}}
		})
	}
	for _, tc := range []struct {
		creatureOf int
		want       string
	}{{2, "Cast Vindicate at Upkeep"}, {1, "Cast Vindicate at Attack"}} {
		bf := append(lands(3), engine(cardID(40), "Upkeep", "your_upkeep", 1), engine(cardID(41), "Attack", "you_attack", 4),
			creature(cardID(42), tc.creatureOf, "Squire", 1, 1))
		v := newView([]protocol.PlayerView{newSeat(0, withHand(kill)), newSeat(1), newSeat(2)},
			withBattlefield(bf...), withTurn(9, 0, "precombat_main"))
		in := input(0, v, passMove(0),
			castMove(t, 0, kill.InstanceID, "Cast Vindicate at Upkeep", cardTarget(cardID(40))),
			castMove(t, 0, kill.InstanceID, "Cast Vindicate at Attack", cardTarget(cardID(41))))
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != tc.want {
			t.Errorf("creature at seat %d: chose %q, want %q", tc.creatureOf, got, tc.want)
		}
	}
}
