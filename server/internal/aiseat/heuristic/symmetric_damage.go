package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// symmetric_damage.go is Config.PriceSymmetricDamage (#6793): a
// permanent whose upkeep damage grows and hits every player alike is a
// race to the bottom, and the bot casts it only when it wins the race.
//
// Descent into Avernus puts two counters on itself in its controller's
// upkeep, then each player makes that many Treasures and takes that much
// damage. The heuristic saw an enchantment that makes Treasures, so the
// group-hug seat cast it at 27 life against 32, 30 and 38 (En-9043, seq
// 1053, judged wrong blind), at 14 heads-up against 27 (E 5012, seq
// 2151) and at 10 life, and died to it each time (#6713, #6793).
//
// The card now declares UpkeepDamageEachPlayerGrows (2). The damage at
// the bot's k-th upkeep after the cast is 2k, so after k upkeeps every
// player has taken k(k+1) and whoever has the least life dies first. The
// cast is refused when the bot dies at an upkeep no later than some live
// opponent does: that opponent outlasts it, and the bot, as its
// controller, can rarely take the engine off the table. The Treasures
// are symmetric too and are left at the price they had.

// symmetricDamageLoses reports whether casting `card` starts a symmetric
// upkeep damage engine that kills the bot no later than every live
// opponent.
func (p *Policy) symmetricDamageLoses(st *state, card *protocol.CardView) bool {
	if !p.cfg.PriceSymmetricDamage || card == nil || card.Purpose == nil {
		return false
	}
	n := card.Purpose.UpkeepDamageEachPlayerGrows
	if n <= 0 {
		return false
	}
	mine := upkeepsToDie(st.myLife(), n)
	for id, e := range st.evals {
		if id == st.me || e == nil || e.Eliminated {
			continue
		}
		if upkeepsToDie(e.Life, n) >= mine {
			return true
		}
	}
	return false
}

// upkeepsToDie is the controller's upkeep at which a player at `life`
// has taken at least that much from an engine adding `n` counters an
// upkeep and dealing its counters: n, 2n, 3n, …, summing to
// n·k(k+1)/2. A player at 0 or less dies at the first.
func upkeepsToDie(life, n int) int {
	k, taken := 0, 0
	for taken < life {
		k++
		taken += n * k
	}
	return max(k, 1)
}

// Answering one on the table (Config.AnswerSymmetricDamage, #6793).
//
// symmetricDamageLoses keeps the bot from casting Descent into a race it
// loses. The other half is a Descent already out, cast by an opponent or
// by the bot before the table's life moved, whose counters are already
// climbing: removal aimed at it was priced as any enchantment's, and in
// En-9043 the group-hug seat at 5 life cast Kynaios over the Austere
// Command that would have destroyed it, then died to its trigger.
//
// From the counters on it now, the damage at its controller's k-th
// upkeep is counters + n·k. When that kills the bot no later than some
// live opponent, taking it off the table is worth what saving the bot's
// seat is, the LethalBonus a kill of a seat is worth, while the bot dies
// within symmetricAnswerUrgent of those upkeeps, falling off as 1/k past
// them (a later death leaves other answers time). A Descent the bot wins the
// race with keeps its price as before, and so does one with the knob
// off.

// symmetricAnswerUrgent is how many of the engine's upkeeps away the
// bot's death may be for removing it to be priced at the whole floor.
const symmetricAnswerUrgent = 2

// symmetricDamageThreat is what removing permanent c is worth to the bot
// when it is a symmetric upkeep damage engine that kills the bot first;
// zero otherwise.
func (st *state) symmetricDamageThreat(cfg Config, c *protocol.CardView) float64 {
	if !cfg.AnswerSymmetricDamage || c == nil || c.Purpose == nil || st.view == nil {
		return 0
	}
	n := c.Purpose.UpkeepDamageEachPlayerGrows
	if n <= 0 || st.evals[st.me] == nil {
		return 0
	}
	if e := st.evals[c.Controller]; e == nil || e.Eliminated {
		return 0
	}
	k0 := 0
	for _, v := range c.Counters {
		k0 += max(v, 0)
	}
	mine := upkeepsToDieFrom(st.myLife(), n, k0)
	loses := false
	for id, e := range st.evals {
		if id == st.me || e == nil || e.Eliminated {
			continue
		}
		if upkeepsToDieFrom(e.Life, n, k0) >= mine {
			loses = true
			break
		}
	}
	if !loses {
		return 0
	}
	return cfg.LethalBonus * min(1, float64(symmetricAnswerUrgent)/float64(mine))
}

// upkeepsToDieFrom is upkeepsToDie for an engine already carrying k0
// counters: the damage at the k-th upkeep is k0 + n·k.
func upkeepsToDieFrom(life, n, k0 int) int {
	k, taken := 0, 0
	for taken < life {
		k++
		taken += k0 + n*k
	}
	return max(k, 1)
}
