package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// venture_cast_triggers_test.go — #8338, Config.PriceVentureCastTriggers
// (venture_triggers.go): a creature whose row ventures as its controller
// casts a spell (Varis, Silverymoon Ranger) or as another creature
// enters (Radiant Solar) is priced with the ventures the hand sets off.

// castVenturerWith prices casting a 3/3 for {1}{G}{G} whose triggered
// row is pp, with `creatures` creature cards and one sorcery beside it
// in hand: the switch on, and off.
func castVenturerWith(t *testing.T, pp *protocol.PurposeView, creatures int) (on, off float64) {
	t.Helper()
	c := creature(cardID(1), 0, "Venturer", 3, 3)
	c.ManaCost = "{1}{G}{G}"
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Purpose: pp}}
	hand := []protocol.CardView{c}
	for i := 0; i < creatures; i++ {
		b := creature(cardID(10+i), 0, "Bear", 2, 2)
		b.ManaCost = "{1}{G}"
		hand = append(hand, b)
	}
	hand = append(hand, protocol.CardView{InstanceID: cardID(30), Name: "Divination", Owner: seatID(0).String(), Controller: seatID(0).String(), TypeLine: "Sorcery", ManaCost: "{2}{U}", KnownByYou: true})
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(swamps(4, 40)...), withTurn(5, 0, "precombat_main"))
	moves := []legal.Move{passMove(0), castMove(t, 0, c.InstanceID, "Cast Venturer")}
	cfg := heuristic.DefaultConfig()
	cfg.PriceVentureCastTriggers = false
	return valueOf(t, heuristic.New(), v, 1, moves...), valueOf(t, heuristic.NewWithConfig(cfg), v, 1, moves...)
}

// No dungeon, so one venture is half Tomb of Annihilation's 3.5.
const oneVenture = 0.5 * 3.5

// Varis: one venture a turn for a creature spell. Three creature cards
// in hand over the two-turn window are two firings; the sorcery sets
// nothing off.
func TestCastVenturerIsPricedOnceATurn(t *testing.T) {
	varis := &protocol.PurposeView{Fires: "you_cast", CastSpells: "creature", OncePerTurn: true, Ventures: 1}
	on, off := castVenturerWith(t, varis, 3)
	if want := off + 2*oneVenture; on < want-0.01 || on > want+0.01 {
		t.Errorf("with three creatures in hand the cast scored %.2f, %.2f off; want %.2f, two ventures", on, off, want)
	}
	on, off = castVenturerWith(t, varis, 1)
	if want := off + oneVenture; on < want-0.01 || on > want+0.01 {
		t.Errorf("with one creature in hand the cast scored %.2f, %.2f off; want %.2f, one venture", on, off, want)
	}
	if on, off = castVenturerWith(t, varis, 0); on != off {
		t.Errorf("with no creature in hand the cast scored %.2f, %.2f off; want the same", on, off)
	}
}

// Radiant Solar: a venture for each other creature it expects to cast.
func TestEntersVenturerIsPricedByTheCreaturesInHand(t *testing.T) {
	solar := &protocol.PurposeView{Fires: "creature_enters", Ventures: 1}
	on, off := castVenturerWith(t, solar, 2)
	if want := off + 2*oneVenture; on < want-0.01 || on > want+0.01 {
		t.Errorf("with two creatures in hand the cast scored %.2f, %.2f off; want %.2f, two ventures", on, off, want)
	}
}
