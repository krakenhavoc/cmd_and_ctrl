package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// untap_permanents_test.go covers Config.IdleUntapPicks (#3615
// judged39): a row whose whole text untaps one target permanent does
// nothing at a permanent that is already untapped.

func untapPicksOff() heuristic.Config {
	c := heuristic.DefaultConfig()
	c.IdleUntapPicks = false
	return c
}

// judged39 (seed 7390111, round 11): Kiora's Follower at the bot's own
// untapped 8/8 nets nothing, so it is priced below passing; switched off
// it keeps the flat activation price and is made.
func TestKiorasFollowerDoesNotUntapAnUntappedCreature(t *testing.T) {
	follower := untapper(cardID(1), "Kiora's Follower", "{T}: Untap another target permanent.", "")
	skulker := creature(cardID(2), 0, "Chasm Skulker", 8, 8)
	m := landUntapMove(t, follower.InstanceID, 0, []map[string]string{cardTarget(skulker.InstanceID)})

	if v, got := untapRank(t, heuristic.DefaultConfig(), follower, m, nil, nil, skulker); v >= 0 || got == m.Label {
		t.Errorf("untap of an untapped creature priced %.2f, chose %q; want below passing", v, got)
	}
	if v, got := untapRank(t, untapPicksOff(), follower, m, nil, nil, skulker); v <= 0 || got != m.Label {
		t.Errorf("switch off: %.2f, chose %q; want the old flat price to activate it", v, got)
	}
}

// A tapped pick of the bot's own keeps the activation's price: the untap
// gives it back (an attacker for a second use, a mana creature).
func TestAnUntapOfAnOwnTappedCreatureKeepsItsPrice(t *testing.T) {
	follower := untapper(cardID(1), "Kiora's Follower", "{T}: Untap another target permanent.", "")
	elf := creature(cardID(2), 0, "Llanowar Elves", 1, 1, tapped())
	m := landUntapMove(t, follower.InstanceID, 0, []map[string]string{cardTarget(elf.InstanceID)})
	on, _ := untapRank(t, heuristic.DefaultConfig(), follower, m, nil, nil, elf)
	off, _ := untapRank(t, untapPicksOff(), follower, m, nil, nil, elf)
	if on != off || on <= 0 {
		t.Errorf("own tapped creature: %.2f on, %.2f off; want the same positive price", on, off)
	}
}

func TestIdleUntapPicksIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().IdleUntapPicks {
		t.Error("DefaultConfig: IdleUntapPicks off")
	}
	if heuristic.BaselineConfig().IdleUntapPicks {
		t.Error("BaselineConfig: IdleUntapPicks on")
	}
}
