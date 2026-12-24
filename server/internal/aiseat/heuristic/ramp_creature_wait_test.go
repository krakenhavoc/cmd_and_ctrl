package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ramp_creature_wait_test.go is bot52's Config.RampCreatureWaits
// (ramp_creature_wait.go): Sakura-Tribe Elder's free sacrifice waits in
// the bot's own main phase while the Elder can block.

const elderSac = "Sacrifice the Elder"

// elderTable is seed 52014 turn 4 cut down: seat 0 (of four) with
// Sakura-Tribe Elder on the battlefield, four lands tapped, at `step` of
// seat `active`'s turn. extra joins the battlefield.
func elderTable(t *testing.T, active int, step string, elderOpts func(*protocol.CardView), extra ...protocol.CardView) aiseat.Input {
	t.Helper()
	e := elder()
	e.SummoningSick = true
	if elderOpts != nil {
		elderOpts(&e)
	}
	lands := manaLands(4, 0, 100)
	for i := range lands {
		lands[i].Tapped = true
	}
	bf := append([]protocol.CardView{e, creature(cardID(2), 1, "Bear", 2, 2)}, lands...)
	bf = append(bf, extra...)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(bigSpell(cardID(40)), bigSpell(cardID(41))), landPlayed(1)), newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4))},
		withBattlefield(bf...), withTurn(4, active, step),
	)
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0), activate(t, 0, e.InstanceID, elderSac, nil))
}

func TestSakuraTribeElderWaitsInItsOwnMainPhase(t *testing.T) {
	main := elderTable(t, 0, "precombat_main", nil)
	off := withConfig(func(c *heuristic.Config) { c.RampCreatureWaits = false })
	if got := chose(t, main, decide(t, off, main)); got != elderSac {
		t.Fatalf("switch off: chose %q; want the sacrifice now, or the test shows nothing", got)
	}
	if d := decide(t, heuristic.New(), main); chose(t, main, d) != "Pass priority" {
		t.Errorf("own main phase: chose %q (%s); want the Elder kept as a blocker", chose(t, main, d), d.Reason)
	}
}

// The waiting Elder is sacrificed in the end step before the bot's turn.
func TestWaitingSakuraTribeElderIsSacrificedBeforeMyTurn(t *testing.T) {
	last := elderTable(t, 3, "end", func(c *protocol.CardView) { c.SummoningSick = false })
	if d := decide(t, heuristic.New(), last); chose(t, last, d) != elderSac {
		t.Errorf("end step before my turn: chose %q (%s); want the sacrifice", chose(t, last, d), d.Reason)
	}
}

// Guards: a landfall payoff on the battlefield wants the land now, and a
// tapped Elder blocks nothing.
func TestSakuraTribeElderIsSacrificedNowForLandfallOrWhenTapped(t *testing.T) {
	payoff := elderTable(t, 0, "precombat_main", nil, courser(cardID(3), 0))
	if d := decide(t, heuristic.New(), payoff); chose(t, payoff, d) != elderSac {
		t.Errorf("with Courser of Kruphix out: chose %q (%s); want the sacrifice now", chose(t, payoff, d), d.Reason)
	}
	tappedElder := elderTable(t, 0, "postcombat_main", func(c *protocol.CardView) { c.Tapped = true; c.SummoningSick = false })
	if d := decide(t, heuristic.New(), tappedElder); chose(t, tappedElder, d) != elderSac {
		t.Errorf("tapped Elder: chose %q (%s); want the sacrifice now", chose(t, tappedElder, d), d.Reason)
	}
}

// Seed 52115: the waiting Elder met an opponent's Deluge of Doom, a
// counted -X/-X the bot cannot read on another player's graveyard, and
// is sacrificed in response.
func TestWaitingSakuraTribeElderAnswersACountedSweep(t *testing.T) {
	deluge := spell(cardID(9), 1, "Deluge of Doom", "{2}{B}")
	deluge.TypeLine = "Sorcery"
	deluge.Purpose = &protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures", How: "minus", AmountCounted: "card_types_in_your_graveyard"}}
	item := protocol.StackItemView{ID: "d", Kind: "spell", Controller: seatID(1).String(), SourceCardID: cardID(9)}
	in := input(0, respond([]protocol.CardView{elder()}, deluge, item), passMove(0), activate(t, 0, cardID(1), elderSac, nil))
	if d := decide(t, heuristic.New(), in); chose(t, in, d) != elderSac {
		t.Errorf("Deluge of Doom on the stack: chose %q (%s); want the Elder sacrificed for its land", chose(t, in, d), d.Reason)
	}
	off := withConfig(func(c *heuristic.Config) { c.RampCreatureWaits = false })
	if got := chose(t, in, decide(t, off, in)); got != "Pass priority" {
		t.Errorf("switch off: chose %q; want the old pass (the test no longer shows the difference)", got)
	}
}
