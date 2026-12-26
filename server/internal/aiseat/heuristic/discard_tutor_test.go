package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// discard_tutor_test.go is Config.DiscardKeepsTutors (#8456): data109,
// seed 10910101 turn 8. `mono-black-aristocrats` ended its turn with
// nine cards and pitched Demonic Tutor and Go for the Throat (−4.50),
// keeping Morbid Opportunist, Exquisite Blood and Burnished Hart: the
// tutor was kept at {1}{B}'s 2.00, below every creature in the hand.

// tutorCleanup is that hand at its cleanup: five lands on the
// battlefield, nine cards in hand and seven the maximum.
func tutorCleanup(t *testing.T) (in func(p *heuristic.Policy) string) {
	t.Helper()
	tutor := spellInHand(cardID(1), "Demonic Tutor", "Sorcery", "{1}{B}")
	tutor.Purpose = &protocol.PurposeView{SearchesLibrary: true, Tutors: 1}
	gftt := spellInHand(cardID(2), "Go for the Throat", "Instant", "{1}{B}")
	opportunist := creature(cardID(3), 0, "Morbid Opportunist", 1, 3)
	opportunist.ManaCost = "{2}{B}"
	hart := creature(cardID(4), 0, "Burnished Hart", 2, 2)
	hart.ManaCost, hart.TypeLine = "{3}", "Artifact Creature — Elk"
	noble := creature(cardID(5), 0, "Falkenrath Noble", 2, 2)
	noble.ManaCost = "{3}{B}"
	bats := creature(cardID(6), 0, "Mirkwood Bats", 2, 3)
	bats.ManaCost = "{3}{B}"
	belcher := creature(cardID(7), 0, "Plague Belcher", 5, 4)
	belcher.ManaCost = "{2}{B}"
	konrad := creature(cardID(8), 0, "Syr Konrad, the Grim", 5, 4)
	konrad.ManaCost = "{3}{B}{B}"
	blood := spellInHand(cardID(9), "Exquisite Blood", "Enchantment", "{4}{B}")
	hand := []protocol.CardView{bats, gftt, hart, blood, tutor, opportunist, noble, konrad, belcher}
	var bf []protocol.CardView
	for i := 0; i < 5; i++ {
		bf = append(bf, manaLand(cardID(50+i), 0, "Swamp", "Basic Land — Swamp", "{B}"))
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1)},
		withBattlefield(bf...), withTurn(8, 0, "cleanup"))
	var moves []legal.Move
	labels := map[string][]string{
		"tutor and answer":       {cardID(1), cardID(2)},
		"answer and opportunist": {cardID(2), cardID(3)},
		"tutor and opportunist":  {cardID(1), cardID(3)},
		"answer and hart":        {cardID(2), cardID(4)},
	}
	for _, l := range []string{"tutor and answer", "tutor and opportunist", "answer and opportunist", "answer and hart"} {
		moves = append(moves, discardMove(t, 0, l, labels[l]...))
	}
	return func(p *heuristic.Policy) string {
		i := input(0, v, moves...)
		return chose(t, i, decide(t, p, i))
	}
}

func TestTheCleanupKeepsATutorOverAWeakerCard(t *testing.T) {
	pick := tutorCleanup(t)
	if got := pick(heuristic.New()); got == "tutor and answer" || got == "tutor and opportunist" {
		t.Fatalf("discarded the tutor: %q", got)
	}
	off := heuristic.DefaultConfig()
	off.DiscardKeepsTutors = false
	if got := pick(heuristic.NewWithConfig(off)); got != "tutor and answer" {
		t.Fatalf("switch off chose %q; want the tutor discarded, as in 10910101", got)
	}
}
