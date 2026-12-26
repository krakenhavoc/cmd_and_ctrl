package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// block_credits.go is Config.BlockDeathCredits and
// Config.BlockCommanderDamage (#6796): two things a block is worth that
// the price left out.
//
// Commander damage. decideBlock priced the damage a block saves at the
// bot's marginal life only. At 30 life a chump of Edgar Markov saves 7
// points the life curve prices at almost nothing, though Edgar has dealt
// 11 and the hit puts it at 18 of 21 (judged window w262). With
// BlockCommanderDamage on, damage saved from an attacking commander is
// priced on that commander's own track as well, and the block takes the
// larger: the life curve at the points it has left before 21
// (Settings.CommanderDamage), and the desperate price when the hit
// leaves BlockChumpLife or less of it.
//
// The blocker's own death value. blockerLoss took a card off a blocker
// with a dies row, once. The bot's other death payoffs did not count, so
// a Soldier token chump under the bot's own Grave Pact and Morbid
// Opportunist, doubled by Teysa Karlov, cost as much as a plain token
// (w233), and a dies row was not doubled (Elenda, w265). With
// BlockDeathCredits on, a blocker the bot loses costs less what the
// bot's death_payoff rows pay for its death (attackerDeathValue, the
// attack side's price of the same thing, #6608), and its own dies row
// pays a card per firing, times one plus the bot's death_extra_triggers.

// commanderSaved is what the damage `saved` from the attacking commander
// atk is worth on its commander-damage track, where `through` is what it
// connects for without this block. Zero for a non-commander or with the
// switch off.
//
// With Config.CommanderChumpWaits (#8542, block_cmdr_chump.go) a chump by
// the bot's own commander that can wait a turn (waits) adds nothing here:
// the same chump next turn saves the same points of the track.
func (p *Policy) commanderSaved(st *state, atk *protocol.CardView, through, saved int, waits bool) float64 {
	if !p.cfg.BlockCommanderDamage || atk == nil || !atk.IsCommander || st.seat == nil || saved <= 0 || waits {
		return 0
	}
	left := st.commanderTrack(atk)
	if left-through <= st.lifeBar(p.cfg.BlockChumpLife) {
		return p.desperateSaved(st, left, through, saved)
	}
	return st.w.LifeCostValue(left, through) - st.w.LifeCostValue(left, through-saved)
}

// commanderTrack is the damage the commander atk has left to deal the bot
// before it loses to commander damage.
func (st *state) commanderTrack(atk *protocol.CardView) int {
	lethal := 21
	if s := st.view.Settings; s != nil && s.CommanderDamage > 0 {
		lethal = s.CommanderDamage
	}
	if st.seat == nil {
		return lethal
	}
	return lethal - st.seat.CommanderDamage[atk.InstanceID]
}

// ownDeathCredit is what the bot gets back when its creature c dies: its
// death_payoff rows (Grave Pact, Morbid Opportunist, Blood Artist), times
// one plus its death_extra_triggers. Zero with the switch off.
func (p *Policy) ownDeathCredit(st *state, c *protocol.CardView) float64 {
	if !p.cfg.BlockDeathCredits || c == nil || c.Controller != st.me {
		return 0
	}
	r := st.reads()
	if r == nil {
		return p.myDeathValue(st, c)
	}
	v, ok := r.credit[c]
	if !ok {
		v = p.myDeathValue(st, c)
		r.credit[c] = v
	}
	return v
}

// diesRowCredit is what a dies row on the bot's blocker c pays as it
// dies: a card (Weights.Hand) per firing, or its creature tokens when
// they are worth more (ownDeathYield), times one plus the bot's
// death_extra_triggers with BlockDeathCredits on; never less than the
// permanent it comes back as (ownDiesRowPays, #7141).
func (p *Policy) diesRowCredit(st *state, c *protocol.CardView) float64 {
	if !p.cfg.BlockDeathCredits {
		return p.ownDiesRowPays(st, c, st.w.Hand)
	}
	return p.ownDiesRowPays(st, c, p.ownDeathYield(st, c)*float64(1+st.deathExtraOf(c.Controller)))
}
