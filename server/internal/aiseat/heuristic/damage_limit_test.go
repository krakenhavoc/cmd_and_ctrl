package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// damage_limit_test.go pins Config.CombatReadsPrevention (#7610) on
// judged-433741be-995-s3's board: a 5/5 trampler that takes at most 1 from
// each source, in front of a 4/4 that would otherwise trade with it.

// damageLimit is CardView.CombatDamageLimit as the wire sends it.
func damageLimit(n int) cardOpt {
	return func(c *protocol.CardView) { c.CombatDamageLimit = &n }
}

func TestABlockDoesNotCountAKillAPreventionStops(t *testing.T) {
	board := func(life, power int, opts ...cardOpt) (string, string, string) {
		t.Helper()
		atk := creature(cardID(20), 1, "Regal Behemoth", power, 5, append(opts, attacking(0))...)
		atk.DamageMarked = 1
		beast := creature(cardID(1), 0, "Beast", 4, 4)
		beast.IsToken = true
		in := blockBoard(t, newSeat(0, withLife(life)), []protocol.CardView{beast}, []protocol.CardView{atk})
		on, why := blockedOn(t, in, nil)
		off, _ := blockedOn(t, in, func(c *heuristic.Config) { c.CombatReadsPrevention = false })
		return on, off, why
	}
	// Prevent all but 1, and prevent all: the Beast dies for nothing.
	for _, n := range []int{0, 1} {
		on, off, why := board(33, 5, damageLimit(n))
		if on != "" {
			t.Errorf("limit %d: blocked %q (%s), want no block", n, on, why)
		}
		if off == "" {
			t.Errorf("limit %d, switch off: no block; the test no longer shows the difference", n)
		}
	}
	// No prevention: the trade stays.
	if on, off, why := board(33, 5); on == "" || on != off {
		t.Errorf("no limit: blocked %q (%s), switch off %q; want the trade both ways", on, why, off)
	}
	// Lethal: the chump stays, kill or no kill.
	if on, _, why := board(5, 5, damageLimit(1)); on == "" {
		t.Errorf("5 life facing 5: no block (%s), want the chump", why)
	}
	// Near lethal: 3 left after the hit.
	if on, _, why := board(8, 5, damageLimit(1)); on == "" {
		t.Errorf("8 life facing 5: no block (%s), want the chump", why)
	}
	// A limit at or above what is left of it stops nothing.
	if on, _, why := board(33, 5, damageLimit(4)); on == "" {
		t.Errorf("limit 4 with 4 toughness left: no block (%s), want the trade", why)
	}
}

// The limit is per source: two 1s kill a creature with 2 toughness left,
// and one deathtouch point kills any.
func TestADamageLimitIsPerSource(t *testing.T) {
	atk := creature(cardID(20), 1, "Raptor", 4, 2, damageLimit(1), attacking(0))
	mine := []protocol.CardView{creature(cardID(1), 0, "Bear", 2, 2), creature(cardID(2), 0, "Cub", 2, 2)}
	in := blockBoard(t, newSeat(0, withLife(12)), mine, []protocol.CardView{atk})
	if on, why := blockedOn(t, in, nil); on == "" {
		t.Errorf("two blockers for 1 each on 2 toughness: no block (%s), want the double block", why)
	}
	atk = creature(cardID(20), 1, "Raptor", 4, 6, damageLimit(1), attacking(0))
	snake := creature(cardID(1), 0, "Snake", 1, 1, withAbilities("deathtouch"))
	in = blockBoard(t, newSeat(0, withLife(33)), []protocol.CardView{snake}, []protocol.CardView{atk})
	if on, why := blockedOn(t, in, nil); on == "" {
		t.Errorf("a deathtouch blocker: no block (%s), want the kill", why)
	}
	atk = creature(cardID(20), 1, "Cho-Manno", 4, 6, damageLimit(0), attacking(0))
	in = blockBoard(t, newSeat(0, withLife(33)), []protocol.CardView{snake}, []protocol.CardView{atk})
	if on, _ := blockedOn(t, in, nil); on != "" {
		t.Errorf("a deathtouch blocker whose damage is all prevented: blocked %q, want none", on)
	}
}
