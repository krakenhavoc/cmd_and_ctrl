package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// own_graveyard_return_test.go pins #7709's
// Config.OwnReturnReadsGraveyard (own_graveyard_return.go): a spell that
// returns every card of a class from the bot's graveyard is not cast,
// nor revealed for its miracle cost, when that graveyard holds none.

const redressChoiceID = "00000000-0000-4000-8000-000000007709"

func redressFate(id string) protocol.CardView {
	return protocol.CardView{
		InstanceID: id, Name: "Redress Fate", Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Sorcery", ManaCost: "{6}{W}{W}", KnownByYou: true,
		Purpose: &protocol.PurposeView{Answers: &[]string{"value"}, ReturnsOwnGraveyard: "artifacts_and_enchantments"},
	}
}

// redressBoard is the bot's precombat main with eight lands and Redress
// Fate in hand, its graveyard holding yard.
func redressBoard(t *testing.T, yard ...protocol.CardView) aiseat.Input {
	t.Helper()
	src := cardID(1)
	me := newSeat(0, withHand(redressFate(src)), withGraveyard(yard...))
	v := newView([]protocol.PlayerView{me, newSeat(1)}, withBattlefield(manaLands(8, 0, 90)...), withTurn(9, 0, "precombat_main"))
	return input(0, v, passMove(0), castMove(t, 0, src, "Cast Redress Fate"))
}

// TestRedressFateIsNotCastIntoAnEmptyGraveyard: judged51's
// judged-e37f6b36-659-s3 in small. Nothing in the bot's graveyard is an
// artifact or an enchantment, so the cast returns nothing: the bot
// passes. With the switch off it casts at the flat price.
func TestRedressFateIsNotCastIntoAnEmptyGraveyard(t *testing.T) {
	in := redressBoard(t, creature(cardID(5), 0, "Grizzly Bears", 2, 2))
	if d := decide(t, heuristic.New(), in); d.Index != 0 {
		t.Errorf("chose %q (%s), want the pass: the graveyard holds nothing it returns", chose(t, in, d), d.Reason)
	}
	cfg := heuristic.DefaultConfig()
	cfg.OwnReturnReadsGraveyard = false
	if d := decide(t, heuristic.NewWithConfig(cfg), in); d.Index != 1 {
		t.Errorf("with the switch off chose %q (%s), want the flat-priced cast", chose(t, in, d), d.Reason)
	}
}

// TestRedressFateStillCastWithAnArtifactToReturn is the guard: a Sol
// Ring in the graveyard is something to return, so the cast is priced as
// with the switch off.
func TestRedressFateStillCastWithAnArtifactToReturn(t *testing.T) {
	ring := protocol.CardView{InstanceID: cardID(6), Name: "Sol Ring", Owner: seatID(0).String(), Controller: seatID(0).String(), TypeLine: "Artifact", ManaCost: "{1}", KnownByYou: true}
	in := redressBoard(t, ring)
	label := in.Moves[1].Label
	on := rankValue(t, heuristic.New(), in, label)
	cfg := heuristic.DefaultConfig()
	cfg.OwnReturnReadsGraveyard = false
	off := rankValue(t, heuristic.NewWithConfig(cfg), in, label)
	if on != off {
		t.Errorf("cast priced %.2f on, %.2f off with an artifact to return; want no change", on, off)
	}
	if d := decide(t, heuristic.New(), in); d.Index != 1 {
		t.Errorf("chose %q (%s), want the cast", chose(t, in, d), d.Reason)
	}
}

// TestRedressFateMiracleRevealDeclinedOnAnEmptyGraveyard: the draw-step
// prompt "Reveal Redress Fate for its miracle cost {3}{W}?" is answered
// no when the cast would return nothing, yes when it returns something.
func TestRedressFateMiracleRevealDeclinedOnAnEmptyGraveyard(t *testing.T) {
	src := cardID(1)
	reveal := func(yard ...protocol.CardView) aiseat.Input {
		me := newSeat(0, withHand(redressFate(src)), withGraveyard(yard...))
		v := newView([]protocol.PlayerView{me, newSeat(1)}, withBattlefield(manaLands(4, 0, 90)...), withTurn(9, 0, "draw"),
			withChoice(protocol.PendingChoiceView{
				ID: redressChoiceID, Kind: "trigger_prompt", Chooser: seatID(0).String(), Count: 1,
				Source: src, Reason: "Reveal Redress Fate for its miracle cost {3}{W}?",
			}))
		return input(0, v, yesNoMoves(t, redressChoiceID)...)
	}
	in := reveal()
	if d := decide(t, heuristic.New(), in); d.Index != 1 {
		t.Errorf("empty graveyard: chose %q (%s), want no", chose(t, in, d), d.Reason)
	}
	cfg := heuristic.DefaultConfig()
	cfg.OwnReturnReadsGraveyard = false
	if d := decide(t, heuristic.NewWithConfig(cfg), in); d.Index != 0 {
		t.Errorf("switch off: chose %q (%s), want yes as before", chose(t, in, d), d.Reason)
	}
	ring := protocol.CardView{InstanceID: cardID(6), Name: "Sol Ring", Owner: seatID(0).String(), Controller: seatID(0).String(), TypeLine: "Artifact", ManaCost: "{1}", KnownByYou: true}
	in = reveal(ring)
	if d := decide(t, heuristic.New(), in); d.Index != 0 {
		t.Errorf("a Sol Ring to return: chose %q (%s), want yes", chose(t, in, d), d.Reason)
	}
}

