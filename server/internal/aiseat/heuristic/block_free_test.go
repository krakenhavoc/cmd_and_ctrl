package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_free_test.go pins #7235 (Config.BlockFreeSurvivors) on boards
// cut down from judged23's three windows. The attacking seat has two
// untapped lands and three cards in hand in each, so trickRisk applies.

func noFreeSurvivors(c *heuristic.Config) { c.BlockFreeSurvivors = false }

func trickOpen() ([]seatOpt, []protocol.CardView) {
	return []seatOpt{withHandCount(3)}, []protocol.CardView{land(cardID(950), 1), land(cardID(951), 1)}
}

// judged-747ff7d2-1779-s1: Courser of Kruphix (2/4) lives through Orzhov
// Advokist (3/6) and saves 3; Titania (5/3) would die.
func TestFreeBlockCourserHoldsTheAdvokist(t *testing.T) {
	opp, lands := trickOpen()
	b := blockTable{
		life:      31,
		attackers: []protocol.CardView{creature(cardID(900), 1, "Orzhov Advokist", 3, 6)},
		blockers:  []protocol.CardView{creature(cardID(1), 0, "Courser of Kruphix", 2, 4), creature(cardID(2), 0, "Titania", 5, 3)},
		opp:       opp,
		others:    lands,
	}
	if got := b.decide(t, nil); got != "Block Orzhov Advokist with Courser of Kruphix" {
		t.Fatalf("chose %q; want Courser's free block", got)
	}
	if got := b.decide(t, noFreeSurvivors); got != "No blocks" {
		t.Fatalf("switch off: chose %q; want No blocks as before", got)
	}
}

// judged-25c769e5-1641-s0: Harmonic Prodigy (1/3) stops 2 commander
// damage from Y'shtola (2/4) and lives.
func TestFreeBlockProdigyStopsCommanderDamage(t *testing.T) {
	opp, lands := trickOpen()
	b := blockTable{
		life:      28,
		attackers: []protocol.CardView{creature(cardID(900), 1, "Y'shtola, Night's Blessed", 2, 4, commander())},
		blockers:  []protocol.CardView{creature(cardID(1), 0, "Harmonic Prodigy", 1, 3)},
		opp:       opp,
		others:    lands,
	}
	if got := b.decide(t, nil); got != "Block Y'shtola, Night's Blessed with Harmonic Prodigy" {
		t.Fatalf("chose %q; want Prodigy's free block", got)
	}
	if got := b.decide(t, noFreeSurvivors); got != "No blocks" {
		t.Fatalf("switch off: chose %q; want No blocks as before", got)
	}
}

// A prowess attacker is a pump the board shows: the trick risk stays.
func TestFreeBlockStillFearsProwess(t *testing.T) {
	opp, lands := trickOpen()
	b := blockTable{
		life:      28,
		attackers: []protocol.CardView{creature(cardID(900), 1, "Monastery Mentor", 2, 4, keywords("prowess"))},
		blockers:  []protocol.CardView{creature(cardID(1), 0, "Harmonic Prodigy", 1, 3)},
		opp:       opp,
		others:    lands,
	}
	if on, off := b.decide(t, nil), b.decide(t, noFreeSurvivors); on != off {
		t.Fatalf("chose %q with the switch and %q without; want the same against prowess", on, off)
	}
}
