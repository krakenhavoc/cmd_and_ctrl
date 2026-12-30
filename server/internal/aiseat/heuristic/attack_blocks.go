package heuristic

import (
	"sort"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_blocks.go: what an attacker earns or loses at a seat that can
// block it (#6609's round-5 windows).
//
// The attack price (attackValue in combat.go) has the defender block
// with whatever profits it most: the attacker it kills, less the
// blocker it loses, plus the damage the block saves at the defender's
// own marginal life. Two things it left out:
//
//   - A block that costs the defender nothing still stops the whole
//     attack (Config.AttackFreeBlocks). Sai, Master Thopterist 1/4 in
//     front of Teysa Karlov 2/4 saves 2 life at 41, which the life
//     curve prices at almost nothing, so the attack kept nearly all its
//     damage value and the focus bonus on top: +1.47 for a swing that
//     deals nothing. With the switch on, the damage a blocker that
//     survives the block saves is priced at what the attack would have
//     earned, so a free block leaves the attack worth nothing, and a
//     block that kills the attacker and lives leaves it worth minus the
//     attacker.
//   - An attacker of mine that dies pays out through my death triggers
//     (Config.AttackDeathTriggers). Midnight Reaper blocked and killed
//     draws a card and, with Butcher of Malakir and Teysa Karlov out,
//     makes each opponent sacrifice two creatures: no defender profits
//     from that block, so the attack is free. With the switch on, what
//     the defender gains by killing the attacker is reduced by what my
//     death_payoff rows pay for its death.
//   - A token the defender blocks with is lost at TokenLossShare of its
//     body (Config.AttackTokenTrades), as the bot's own token blocker is
//     (#6611, block_value.go). Zulaport Cutthroat 1/1 into a Soldier
//     token: its death drains through Blood Artist, but the defender
//     still trades a token for the bot's engine.

// attackerDeathValue is what my death_payoff rows pay when atk dies, times
// one plus my death-trigger doublers (Teysa Karlov). The attacker's own
// rows are left out, as deathPayoffRows leaves out a sacrificed payoff:
// whether a payoff sees its own death is printed text the wire does not
// carry. Zero with Config.AttackDeathTriggers off.
func (p *Policy) attackerDeathValue(st *state, atk *protocol.CardView) float64 {
	if !p.cfg.AttackDeathTriggers || atk == nil || atk.Controller != st.me {
		return 0
	}
	return p.myDeathValue(st, atk)
}

// myDeathValue is what my death_payoff rows other than c's own pay when
// my creature c dies, times one plus my death-trigger doublers, edicts
// priced by edictValue (#6608; a blocker's death, #6796).
func (p *Policy) myDeathValue(st *state, atk *protocol.CardView) float64 {
	mult, edicts := 1, 0
	var v float64
	for _, c := range st.bfCards() {
		if c.Controller != st.me || c.Unimplemented {
			continue
		}
		mult += deathExtraTriggers(c)
		if c.InstanceID == atk.InstanceID {
			continue
		}
		for i := range c.AbilityRows {
			r := &c.AbilityRows[i]
			pp := r.Purpose
			if r.Kind != "triggered" || pp == nil || !pp.DeathPayoff {
				continue
			}
			if isEdict(pp) {
				edicts++
				continue
			}
			once := p.deathRowValue(st, pp)
			if once <= 0 {
				// Declares nothing it pays: the generic price of a
				// payoff row (sacrifice.go).
				once = p.cfg.DeathPayoff
			}
			v += once
		}
	}
	return v*float64(mult) + st.edictValue(edicts*mult)
}

// deathRowValue is what one firing of a death_payoff row pays, by what it
// declares: cards drawn, life drained from each opponent or a target,
// life gained. A row that declares none of these is priced at
// Config.DeathPayoff.
// An edict is priced by edictValue, across its firings.
func (p *Policy) deathRowValue(st *state, pp *protocol.PurposeView) float64 {
	v := float64(pp.Draws) * st.w.Hand
	live := 0
	for _, o := range st.opps {
		if o.Life > 0 {
			live++
		}
	}
	v += float64((pp.LoseLifeEachOpponent+pp.DamageEachOpponent)*live) * p.cfg.DamageToOpponent
	if e := entryAt(pp, 0); e != nil {
		v += float64(e.LifeLoss+e.Damage) * p.cfg.DamageToOpponent
	}
	if pp.LifeGain > 0 && st.myEval != nil {
		v += float64(pp.LifeGain) * st.w.MarginalLife(st.myEval.Life)
	}
	// #7141 (Config.BlockSourceGrowth): the counters it puts on its own
	// source (Elenda).
	if p.cfg.BlockSourceGrowth && pp.SourceCounters > 0 {
		v += float64(pp.SourceCounters) * (st.w.Power + st.w.Toughness)
	}
	return v
}

// isEdict reports whether a death_payoff row removes with no target:
// each opponent sacrifices a creature (Butcher of Malakir).
func isEdict(pp *protocol.PurposeView) bool {
	return pp.Declares("remove") && entryAt(pp, 0) == nil
}

// edictValue is what n edicts are worth: each live opponent sacrifices
// its n cheapest creatures (their choice, so the cheapest go first),
// priced as bodies.
func (st *state) edictValue(n int) float64 {
	var v float64
	for _, o := range st.opps {
		if o.Life <= 0 {
			continue
		}
		var vals []float64
		for _, c := range st.bfCards() {
			if c.Controller == o.ID && isCreature(c) {
				vals = append(vals, st.w.CombatValue(c))
			}
		}
		sort.Float64s(vals)
		for i := 0; i < n && i < len(vals); i++ {
			v += vals[i]
		}
	}
	return v
}

// freeBlockSaves is the damage value a block by a blocker that survives
// saves the defender (Config.AttackFreeBlocks): the whole of what the
// attack would have earned, since nothing gets through and the defender
// loses nothing. Otherwise saved, the damage at the defender's marginal
// life.
func (p *Policy) freeBlockSaves(damage, saved float64, attackerKills bool) float64 {
	if !p.cfg.AttackFreeBlocks || attackerKills {
		return saved
	}
	return max(damage, saved)
}

// blockedOutright reports whether attackValue's reason has the defender
// block the attacker, so that, with Config.AttackFreeBlocks, none of its
// damage reaches the seat and the seat's threat does not scale it.
func (p *Policy) blockedOutright(reason string) bool {
	reason = withoutSweepNote(reason)
	return p.cfg.AttackFreeBlocks && (reason == "blocked at a loss" || reason == "gang-blocked at a loss")
}

// defenderBlockerLoss is what the defender loses when its blocker b dies
// blocking: its body, and with Config.AttackTokenTrades a token's body at
// Config.TokenLossShare.
func (p *Policy) defenderBlockerLoss(st *state, b *protocol.CardView) float64 {
	v := st.w.CombatValue(b)
	if p.cfg.AttackTokenTrades && b.IsToken && !b.IsCommander {
		v *= p.cfg.TokenLossShare
	}
	return v
}
