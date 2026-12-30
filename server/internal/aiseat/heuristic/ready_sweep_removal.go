package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ready_sweep_removal.go is bot247's Config.RemovalStopsReadySweep (#9055):
// removal at an opponent's Nevinyrral's Disk is worth the board the Disk
// would take from the bot.
//
// Removal is priced by the permanent it takes, and a Disk is an artifact
// with no power. In seed 24700205, round 14, the bot held Beast Within
// beside six creatures and Millikin. An opponent's Disk had just entered
// tapped, next to seven lands. The bot cast its commander instead, and the
// Disk took the whole board the next round.
//
// With the switch on, removal at such a permanent is worth at least what
// its sweep would cost the bot: sweepCostBy, the bot's share of the board
// less what the sweep takes from the opponents, in ScoreEval's units. That
// is a floor, as the lethal floors of removal_threat.go are, and it holds
// only when all of these do:
//
//   - The controller can pay for the row, or has the loyalty for it, and
//     its next turn comes before the bot's (its lands and a tapped Disk
//     untap then).
//   - It can't use the row now. A Disk that is untapped beside an untapped
//     land is fired in response to the removal, and an ability on the stack
//     resolves without its source (CR 113.7a), so the removal saves
//     nothing. The bot's window is the turn the Disk is tapped, or its
//     controller has no mana up. A sorcery-speed row and a loyalty ability
//     are never a response.
//   - The sweep helps its controller too, by the same count from that seat.
//     Nobody fires a wipe that costs them more than it takes.
//
// A row whose reach is "mana value equal to" its counters (Ratchet Bomb) is
// skipped: the view gives its class as every nonland permanent, and it
// takes a few of them.

// readySweepFloor is the least that removing opposing permanent c is worth
// for the sweeps it has ready: the dearest one's cost to the bot. Zero with
// the switch off and for a permanent with none.
func (st *state) readySweepFloor(cfg Config, c *protocol.CardView) float64 {
	if !cfg.RemovalStopsReadySweep || !cfg.PriceSweeps || c == nil || c.Unimplemented ||
		st.view == nil || c.Controller == st.me || st.mate(c.Controller) {
		return 0
	}
	var worst float64
	for i := range c.ActivatedAbilities {
		a := &c.ActivatedAbilities[i]
		if a.Purpose == nil || a.Purpose.Sweep == nil || strings.Contains(a.Label, "mana value equal to") ||
			!st.sweepRowAwaitsTurn(c, a) {
			continue
		}
		cost := st.sweepCostBy(cfg, a.Purpose.Sweep, c.Controller, 0)
		if cost > worst && st.sweepSuits(cfg, a.Purpose.Sweep, c.Controller) {
			worst = cost
		}
	}
	return worst
}

// sweepSuits reports whether sweep s leaves its controller better off. With
// a teammate on the view the seats' sides are the bot's, not that seat's,
// so a sweep that costs the bot is taken to suit an opponent.
func (st *state) sweepSuits(cfg Config, s *protocol.SweepView, controller string) bool {
	for _, e := range st.evals {
		if e.Teammate {
			return true
		}
	}
	after := st.sweepAfterBy(cfg, s, controller, 0)
	return after != nil && st.w.ScoreEval(after, controller) > st.w.ScoreEval(st.evals, controller)
}

// sweepRowAwaitsTurn reports whether the controller of opposing permanent c
// can activate its row a in its next turn, before the bot's, and can't
// activate it now in response.
func (st *state) sweepRowAwaitsTurn(c *protocol.CardView, a *protocol.ActivatedAbilityView) bool {
	if a.Exhausted || a.PowerUpUsed || a.CantActivate != "" || !st.turnsBeforeMine(c.Controller) {
		return false
	}
	if a.LoyaltyCost != nil {
		return !a.LoyaltyCostX && c.Counters["loyalty"]+*a.LoyaltyCost >= 0
	}
	if a.TapCost && WontUntap(c) {
		return false
	}
	sources, open := 0, 0
	for _, o := range st.bfCards() {
		if o.Controller != c.Controller || len(o.ManaAbilities) == 0 || o.InstanceID == c.InstanceID {
			continue
		}
		if !WontUntap(o) {
			sources++
		}
		if !o.Tapped {
			open++
		}
	}
	need := manaValue(a.ManaCost, 0)
	if need > sources {
		return false
	}
	sick := c.SummoningSick && !c.ActivatesAsThoughHaste
	return a.SorcerySpeed || need > open || a.TapCost && (c.Tapped || sick)
}

// turnsBeforeMine reports whether seat's next turn comes before the bot's,
// in seat order from the active player.
func (st *state) turnsBeforeMine(seat string) bool {
	seats := st.view.Seats
	n, as := len(seats), st.view.Turn.ActiveSeat
	if as < 0 || as >= n {
		return false
	}
	for k := 1; k <= n; k++ {
		switch seats[(as+k)%n].ID {
		case seat:
			return true
		case st.me:
			return false
		}
	}
	return false
}
