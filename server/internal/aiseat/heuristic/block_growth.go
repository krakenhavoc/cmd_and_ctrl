package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_growth.go is Config.BlockDeathGrowth (#6899): a block is charged
// for the +1/+1 counters its deaths put on an opposing team.
//
// In the round-11 judged window judged-4b0d0181-1971-s2 the bot, at 42
// life, blocked a 2/2 Solemn Simulacrum with a 2/2 Soldier. Both die,
// and the attacking seat's Cordial Vampire ("Whenever this creature or
// another creature dies, put a +1/+1 counter on each Vampire you
// control") puts a counter on each of its twenty Vampires twice over: 40
// power and toughness to stop 2 damage at 42 life. The row declared no
// purpose, so the trade scored as a plain even one.
//
// The catalog now declares it: a death_payoff row's TeamCounters, the
// counters one death puts on each of its controller's creatures of
// TeamSubtype. With the switch on, every creature a block kills (the
// attacker, when the block turns its death on, and each blocker the
// block adds to the losses) fires each opposing such row that sees that
// death, times one plus that seat's death_extra_triggers. The counters
// land on the seat's matching creatures that survive the combat, each
// priced like any +1/+1 counter (Power + Toughness), and the board the
// seat gains is charged through giftsValue: the opposition weights'
// share of it, as a gift to that seat is.
//
// #7141 (Config.BlockSourceGrowth): a death_payoff row may grow its own
// source rather than a team (SourceCounters: Elenda, the Dusk Rose's
// counter for each other creature that dies). Each death it sees puts
// those counters on the source, when the source survives the combat.
// In blocks1's t13w07 (seed 142305, round 12) the bot's Evolution Sage
// blocked a Soldier token whose death put two counters on Elenda under
// Teysa, rather than kill the 1/1 Elenda and live.
//
// A chump the bot needs to live is not charged: when what gets through
// leaves it at BlockChumpLife or less, or the next attack is lethal, a
// counter on the attacking team matters less than surviving
// (judged-422b22be-2040-s3, Warriors chumping a Vampire table with
// Cordial Vampire attacking at 53 life against 71 power).

// deathGrowthCost is what the deaths in dying cost the bot through the
// opposing seats' team-counter death payoffs.
func (p *Policy) deathGrowthCost(st *state, dying []*protocol.CardView) float64 {
	if !p.cfg.BlockDeathGrowth || len(dying) == 0 {
		return 0
	}
	gone := make(map[string]bool, len(dying))
	for _, d := range dying {
		gone[d.InstanceID] = true
	}
	gifts := map[string]*giftAmounts{}
	for _, c := range st.bfCards() {
		if c.Controller == st.me || c.Unimplemented {
			continue
		}
		for i := range c.AbilityRows {
			r := &c.AbilityRows[i]
			pp := r.Purpose
			if r.Kind != "triggered" || pp == nil || !pp.DeathPayoff {
				continue
			}
			// #7141 (Config.BlockSourceGrowth): a row that grows its own
			// source (Elenda) instead of a team.
			self := p.cfg.BlockSourceGrowth && pp.SourceCounters > 0 && isCreature(c) && !gone[c.InstanceID] && !c.CantHaveCounters
			if pp.TeamCounters <= 0 && !self {
				continue
			}
			fires := 0
			for _, d := range dying {
				if (d.Controller == c.Controller || pp.DeathPayoffAnyCreature) && !(pp.DeathPayoffOthersOnly && d.InstanceID == c.InstanceID) {
					fires++
				}
			}
			if fires == 0 {
				continue
			}
			grown := 0
			if pp.TeamCounters > 0 {
				for _, b := range st.bfCards() {
					if b.Controller == c.Controller && !gone[b.InstanceID] && isCreature(b) && !b.CantHaveCounters &&
						(pp.TeamSubtype == "" || hasSubtypeWord(b, strings.ToLower(pp.TeamSubtype))) {
						grown++
					}
				}
			}
			n := grown * pp.TeamCounters
			if self {
				n += pp.SourceCounters
			}
			if n == 0 {
				continue
			}
			g := gifts[c.Controller]
			if g == nil {
				g = &giftAmounts{}
				gifts[c.Controller] = g
			}
			n *= fires * (1 + st.seatDeathExtraTriggers(c.Controller))
			g.strength += float64(n) * (st.w.Power + st.w.Toughness)
		}
	}
	if len(gifts) == 0 {
		return 0
	}
	return -p.giftsValue(st, gifts, nil)
}

// seatDeathExtraTriggers is the death_extra_triggers seat's permanents
// add (Teysa Karlov's 1).
func (st *state) seatDeathExtraTriggers(seat string) int {
	n := 0
	for _, c := range st.bfCards() {
		if c.Controller == seat && !c.Unimplemented {
			n += deathExtraTriggers(c)
		}
	}
	return n
}

// blockDeaths is the creatures a block of atk by gang kills that the
// block by have alone did not: the attacker, when gang turns its death
// on, and the blockers gang loses beyond have's losses, less kept.
func blockDeaths(st *state, atk *protocol.CardView, have, gang, kept []*protocol.CardView) []*protocol.CardView {
	var out []*protocol.CardView
	if gangKills(atk, gang) && !gangKills(atk, have) {
		out = append(out, atk)
	}
	before := st.losses(atk, have)
	for _, c := range st.losses(atk, gang) {
		if !containsCard(before, c) && !containsCard(kept, c) {
			out = append(out, c)
		}
	}
	return out
}
