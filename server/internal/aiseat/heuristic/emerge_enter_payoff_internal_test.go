package heuristic

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// emerge_enter_payoff_internal_test.go — #9597 on judged118's position
// judged-6b9dcbda-646-s1 (seed 11800301 turn 5, copied here as
// testdata/9597-tromokratis-off-xeketh.json.gz): Tromokratis emerged off
// Xeketh (+4.79) over the same cast off The Watcher in the Water (−4.61).
// The position was recorded before Xeketh's loot declared a purpose, so
// the test puts today's declaration on its row: the emerge off the Watcher
// gains the loot, and the emerge off Xeketh, which draws nothing, keeps its
// price. (#9595's Config.SacrificeReadsStun is what reads the Watcher's
// nine stun counters.)

// emergeValues prices each emerge cast in the position under cfg, keyed by
// "<spell> off <fodder>".
func emergeValues(t *testing.T, cfg Config) map[string]float64 {
	t.Helper()
	in := loadTestdataInput(t, "testdata/9597-tromokratis-off-xeketh.json.gz")
	for i := range in.View.Battlefield.Cards {
		c := &in.View.Battlefield.Cards[i]
		if c.Name != "Xeketh, Revenist Faithful" {
			continue
		}
		for j := range c.AbilityRows {
			if r := &c.AbilityRows[j]; r.Kind == "triggered" {
				r.Purpose = &protocol.PurposeView{Fires: "creature_emerges", Draws: 2, Discards: 1}
			}
		}
	}
	_, tr, err := NewWithConfig(cfg).DecideTraced(t.Context(), in)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]float64{}
	for _, c := range tr.Candidates {
		l := in.Moves[c.Index].Label
		spell, rest, ok := strings.Cut(strings.TrimPrefix(l, "Cast "), " (Emerge")
		if !ok {
			continue
		}
		_, fodder, _ := strings.Cut(rest, "exiling ")
		out[spell+" off "+strings.TrimSuffix(fodder, ")")] = c.Value
	}
	return out
}

func TestXekethsLootIsCreditedToTheEmergeThatKeepsXeketh(t *testing.T) {
	off := DefaultConfig()
	off.PriceEmergeEnterPayoffs = false
	on, was := emergeValues(t, DefaultConfig()), emergeValues(t, off)
	const keep, lose = "Tromokratis off The Watcher in the Water", "Tromokratis off Xeketh, Revenist Faithful"
	if _, ok := on[keep]; !ok {
		t.Fatalf("no emerge off the Watcher priced: %v", on)
	}
	if on[keep] <= was[keep] {
		t.Errorf("emerge off the Watcher: %.2f with the switch, %.2f without; want the loot credited", on[keep], was[keep])
	}
	if on[lose] != was[lose] {
		t.Errorf("emerge off Xeketh: %.2f with the switch, %.2f without; want no change", on[lose], was[lose])
	}
}
