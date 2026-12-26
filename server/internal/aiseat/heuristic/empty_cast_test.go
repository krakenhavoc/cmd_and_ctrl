package heuristic_test

import (
	"fmt"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// empty_cast_test.go pins #8414's Config.RefuseUntargetedEmptyCast
// (empty_cast.go): a spell that declares it does nothing with no target
// (Finale of Promise) is not cast with none.

func finaleOfPromise(id string) protocol.CardView {
	return protocol.CardView{
		InstanceID: id, Name: "Finale of Promise", Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Sorcery", ManaCost: "{X}{R}{R}", KnownByYou: true, TargetMode: "card_in_graveyard",
		Purpose: &protocol.PurposeView{EmptyWhen: "without_targets"},
	}
}

func finaleMove(t *testing.T, id string, x int, targets ...map[string]string) legal.Move {
	t.Helper()
	params := map[string]any{"instance_id": id, "from_zone": "hand", "x_value": x}
	label := fmt.Sprintf("Cast Finale of Promise for X=%d", x)
	if len(targets) > 0 {
		params["targets"] = targets
		label += " targeting a card"
	}
	return legal.Move{
		Type: legal.TypeCastSpell, Player: seatID(0), Kind: legal.KindCast,
		Label: label, Source: uuid.MustParse(id), Params: mustJSON(t, params),
	}
}

// finaleBoard is the bot's precombat main with ten red lands and Finale
// of Promise in hand, its graveyard holding yard, offered moves.
func finaleBoard(t *testing.T, yard []protocol.CardView, moves ...legal.Move) aiseat.Input {
	t.Helper()
	me := newSeat(0, withHand(finaleOfPromise(cardID(1))), withGraveyard(yard...))
	v := newView([]protocol.PlayerView{me, newSeat(1)}, withBattlefield(manaLands(10, 0, 90)...), withTurn(9, 0, "precombat_main"))
	return input(0, v, append([]legal.Move{passMove(0)}, moves...)...)
}

// TestFinaleOfPromiseIsNotCastWithNoTarget: judged86's T2-07 in small.
// Only an enchantment is in the graveyard, so the bare X=8 cast is the
// only Finale move and does nothing: the bot passes. With the switch
// off it casts at the flat price that climbs with X.
func TestFinaleOfPromiseIsNotCastWithNoTarget(t *testing.T) {
	ench := protocol.CardView{InstanceID: cardID(5), Name: "The Mending of Dominaria", Owner: seatID(0).String(), Controller: seatID(0).String(), TypeLine: "Enchantment — Saga", KnownByYou: true}
	in := finaleBoard(t, []protocol.CardView{ench}, finaleMove(t, cardID(1), 8))
	if d := decide(t, heuristic.New(), in); d.Index != 0 {
		t.Errorf("chose %q (%s), want the pass: with no target it does nothing", chose(t, in, d), d.Reason)
	}
	cfg := heuristic.DefaultConfig()
	cfg.RefuseUntargetedEmptyCast = false
	if d := decide(t, heuristic.NewWithConfig(cfg), in); d.Index != 1 {
		t.Errorf("with the switch off chose %q (%s), want the flat-priced cast", chose(t, in, d), d.Reason)
	}
}

// TestFinaleOfPromiseTargetedCastKeepsItsPrice is the guard: a cast
// that picks a card is priced as with the switch off, and is still
// taken over the bare one.
func TestFinaleOfPromiseTargetedCastKeepsItsPrice(t *testing.T) {
	bolt := protocol.CardView{InstanceID: cardID(6), Name: "Lightning Bolt", Owner: seatID(0).String(), Controller: seatID(0).String(), TypeLine: "Instant", ManaCost: "{R}", KnownByYou: true}
	in := finaleBoard(t, []protocol.CardView{bolt}, finaleMove(t, cardID(1), 1), finaleMove(t, cardID(1), 1, cardTarget(cardID(6))))
	label := in.Moves[2].Label
	on := rankValue(t, heuristic.New(), in, label)
	cfg := heuristic.DefaultConfig()
	cfg.RefuseUntargetedEmptyCast = false
	off := rankValue(t, heuristic.NewWithConfig(cfg), in, label)
	if on != off {
		t.Errorf("targeted cast priced %.2f on, %.2f off; want no change", on, off)
	}
	if bare := rankValue(t, heuristic.New(), in, in.Moves[1].Label); bare >= 0 {
		t.Errorf("bare cast priced %.2f, want below the pass", bare)
	}
}
