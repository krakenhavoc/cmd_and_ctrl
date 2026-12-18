package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// exile_removal_test.go is #6789's declared exile and gift-only survive
// under Config.SurviveSavesByThreat: protection that protects nothing is
// not paid for.

// Dn-9062 s2 seq 1012: an opponent's Deadly Rollick, an exile, targets
// Mondrak; an indestructible counter does not stop it. A Murder still
// gets the answer (ADR 0142's regenerate-the-targeted-troll is the same
// rule for regeneration).
func TestSurviveRowDoesNotAnswerATargetedExile(t *testing.T) {
	rollick, item := removal(1, cardID(9), cardID(1))
	rollick.Name = "Deadly Rollick"
	rollick.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}, RemovesByExile: true}
	in := input(0, respond([]protocol.CardView{mondrak(false)}, rollick, item), passMove(0), activate(t, 0, cardID(1), mondrakRow, nil))
	if got := chose(t, in, decide(t, fullSurvive(), in)); got != mondrakRow {
		t.Fatalf("without the switch the heuristic chose %q: the test shows nothing", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("against a targeted exile the heuristic chose %q, want a pass", got)
	}
	murder, mItem := removal(1, cardID(9), cardID(1))
	in = input(0, respond([]protocol.CardView{mondrak(false)}, murder, mItem), passMove(0), activate(t, 0, cardID(1), mondrakRow, nil))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != mondrakRow {
		t.Errorf("against a Murder the heuristic chose %q, want the counter", got)
	}
}

// Ds-9060 s1 seq 1145: the bot's own Supreme Verdict is on the stack,
// and Dawn's Truce saves its creatures only with the gift promised.
func TestDawnsTruceSavesFromAWipeOnlyWithItsGift(t *testing.T) {
	truce := spell(cardID(5), 0, "Dawn's Truce", "{1}{W}")
	truce.TypeLine = "Instant"
	truce.Purpose = &protocol.PurposeView{Answers: &[]string{"protect", "survive"}, SurviveNeedsGift: true}
	truce.OptionalCosts = []protocol.OptionalCostView{{
		Index: 0, Key: "gift", Label: "Gift a card", MaxTimes: 1, ChoosesOpponent: true,
		OpponentOptions: []string{seatID(1).String()},
	}}
	verdict := sorcery(cardID(9), 0, "Supreme Verdict", "{1}{W}{W}{U}",
		&protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures", How: "destroy"}})
	item := protocol.StackItemView{ID: "item-verdict", Kind: "spell", Controller: seatID(0).String(), SourceCardID: cardID(9)}
	board := append(lands(2), creature(cardID(1), 0, "Dragonlord Ojutai", 5, 4, keywords("flying")),
		creature(cardID(2), 0, "Welcoming Vampire", 2, 3, keywords("flying")),
		creature(cardID(3), 1, "Grizzly Bears", 2, 2))
	v := newView([]protocol.PlayerView{newSeat(0, withHand(truce)), newSeat(1)},
		withBattlefield(board...), withStack(verdict), withStackItems(item), withTurn(7, 0, "precombat_main"))
	const plain, gifted = "Cast Dawn's Truce", "Cast Dawn's Truce (Gift a card)"
	in := input(0, v, passMove(0), giftCast(t, cardID(5), plain, -1), giftCast(t, cardID(5), gifted, 1))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != gifted {
		t.Errorf("with its own wipe on the stack the heuristic chose %q, want the gift", got)
	}
	if got := chose(t, in, decide(t, fullSurvive(), in)); got != plain {
		t.Errorf("without the switch the heuristic chose %q; the old price took the plain cast", got)
	}
}
