package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sweep_opponent_damage_test.go pins Config.PriceSweepOpponentDamage
// (#7655): Chandra's Ignition's damage to each opponent.

func TestASweepsDamageToEachOpponent(t *testing.T) {
	ignition := spell(cardID(1), 0, "Chandra's Ignition", "{3}{R}{R}")
	ignition.Purpose = &protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures", How: "damage",
		AmountCounted: "target_power", SparesTarget: true, DamagesOpponents: true}}
	const cast = "Cast Chandra's Ignition"
	flier := func(opts ...cardOpt) protocol.CardView {
		return creature(cardID(2), 0, "Dragon", 6, 6, append(opts, keywords("flying"))...)
	}
	for _, tc := range []struct {
		name    string
		dragon  protocol.CardView
		others  []protocol.CardView
		life    int
		on, off bool
	}{
		// The bot's own board is worth more than the one it sweeps, so
		// only the damage can pay for the cast.
		{"the damage alone kills", flier(tapped()), nil, 6, true, false},
		{"the damage and the spared creature's attack kill", flier(), nil, 12, true, false},
		{"a tapped creature adds no attack", flier(tapped()), nil, 12, false, false},
		{"the creatures it kills add no attack", flier(tapped()),
			[]protocol.CardView{creature(cardID(5), 0, "Bird", 6, 1, keywords("flying"))}, 12, false, false},
		{"six more than both", flier(), nil, 18, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			board := append([]protocol.CardView{tc.dragon,
				creature(cardID(3), 0, "Bear", 3, 3, tapped()), creature(cardID(4), 0, "Bear", 3, 3, tapped())}, tc.others...)
			board = append(board, lands(5)...)
			v := newView([]protocol.PlayerView{newSeat(0, withHand(ignition)), newSeat(1, withLife(tc.life))},
				withBattlefield(board...), withTurn(9, 0, "precombat_main"))
			in := input(0, v, passMove(0), castMove(t, 0, cardID(1), cast, cardTarget(cardID(2))))
			check := func(when string, p *heuristic.Policy, want bool) {
				t.Helper()
				d := decide(t, p, in)
				if got := chose(t, in, d) == cast; got != want {
					t.Errorf("%s: cast = %v (%s), want %v", when, got, d.Reason, want)
				}
			}
			check("on", heuristic.New(), tc.on)
			check("off", withConfig(func(c *heuristic.Config) { c.PriceSweepOpponentDamage = false }), tc.off)
		})
	}
}
