package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// plan_rock_funds_test.go is #7484 (Config.PlanRockFundsSet): a late
// mana rock priced below zero still belongs in a turn plan whose other
// member its mana pays for this turn.

// vihaanBoard is judged-1f906a25-1648-s3 (judged46, seed 7545100, round
// 8, otc-most-wanted): two Swamps, a Mountain and an untapped
// Commander's Sphere, with Arcane Signet and Vihaan, Goldwaker in hand.
// The Signet first (the two Swamps), then Vihaan (the Mountain, the
// Sphere's {W} and the Signet's {B}) casts both. Vihaan first leaves one
// Swamp, and the Signet waits.
func vihaanBoard(t *testing.T, extraLands int) aiseat.Input {
	t.Helper()
	sphere := rock(cardID(4), 0, "Commander's Sphere", "{3}", protocol.ManaAbilityView{TapCost: true, Produced: "{W|B|R}"})
	bf := []protocol.CardView{
		planSwamp(cardID(1)), planSwamp(cardID(2)),
		basicLand(cardID(3), "Mountain", "Mountain", "{R}"),
		sphere,
	}
	for i := 0; i < extraLands; i++ {
		bf = append(bf, planSwamp(cardID(20+i)))
	}
	vihaan := creature(cardID(11), 0, "Vihaan, Goldwaker", 4, 4, withCost("{R}{W}{B}"))
	vihaan.TypeLine = "Legendary Creature — Human Rogue"
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(arcaneSignet(cardID(10), 0), vihaan)), newSeat(1)},
		withTurn(8, 0, "precombat_main"),
		withBattlefield(bf...),
	)
	return input(0, v,
		passMove(0),
		stampedCast(t, cardID(11), "Cast Vihaan, Goldwaker", "{R}{W}{B}"),
		stampedCast(t, cardID(10), "Cast Arcane Signet", "{2}"),
	)
}

func rockFundsOff(c *heuristic.Config) { c.PlanRockFundsSet = false }

// TestRockThatPaysForTheOtherCastGoesFirst: the Signet's mana pays for
// Vihaan this turn, so the set of both is not worth less than Vihaan
// alone, and the Signet is cast first.
func TestRockThatPaysForTheOtherCastGoesFirst(t *testing.T) {
	in := vihaanBoard(t, 0)
	off := decideWith(t, in, rockFundsOff)
	if got := moveLabel(in, off); got != "Cast Vihaan, Goldwaker" {
		t.Fatalf("with PlanRockFundsSet off the bot casts %q (%s); this board no longer shows the problem", got, off.Reason)
	}
	on := decideWith(t, in, nil)
	if got := moveLabel(in, on); got != "Cast Arcane Signet" {
		t.Errorf("the bot casts %q (%s), want Arcane Signet, then Vihaan", got, on.Reason)
	}
}

// TestRockWhoseManaGoesUnspentStaysOut: with three more Swamps both
// casts fit and the Signet's own mana is left over, so it pays for
// nothing this turn and keeps its late price: Vihaan goes first.
func TestRockWhoseManaGoesUnspentStaysOut(t *testing.T) {
	in := vihaanBoard(t, 3)
	if d := decideWith(t, in, nil); moveLabel(in, d) != "Cast Vihaan, Goldwaker" {
		t.Errorf("the bot casts %q (%s), want Vihaan", moveLabel(in, d), d.Reason)
	}
}

// TestRockFundsOnlyAPair: with a second spell that also needs the
// Signet's mana, the three-card set keeps the Signet's late price, so
// the switch changes nothing there: the bot casts what it would with
// the switch off.
func TestRockFundsOnlyAPair(t *testing.T) {
	in := vihaanBoard(t, 2)
	bear := creature(cardID(12), 0, "Grizzly Bears", 2, 2, withCost("{1}{B}"))
	bear.TypeLine = "Creature — Bear"
	in.View.Seats[0].Hand.Cards = append(in.View.Seats[0].Hand.Cards, bear)
	in.View.Seats[0].Hand.Count++
	in.Moves = append(in.Moves, stampedCast(t, cardID(12), "Cast Grizzly Bears", "{1}{B}"))
	off := decideWith(t, in, rockFundsOff)
	on := decideWith(t, in, nil)
	if moveLabel(in, on) != moveLabel(in, off) {
		t.Errorf("with the switch the bot casts %q (%s), without it %q (%s): a set of three is not lifted", moveLabel(in, on), on.Reason, moveLabel(in, off), off.Reason)
	}
}
