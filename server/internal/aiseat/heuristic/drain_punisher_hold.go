package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// drain_punisher_hold.go is Config.DrainReleasesHold (#10375): #8506's
// release of held removal (cast_punisher_hold.go) for a death-payoff
// drain, not only a cast payoff.
//
// #6596 (hold_removal.go) keeps instant removal for the end step before
// the bot's turn, and #8506 lets it go at an opposing cast payoff whose
// trigger is hurting the bot on the stack in its controller's turn. A
// death payoff is another row kind, so it kept the hold. In bot388's seed
// 38810303 (curated table 3, round 8) orzhov-aristocrats looped Woe
// Strider's "Sacrifice another creature: Scry 1" into Cruel Celebrant,
// Elas il-Kor and Bastion of Remembrance in its postcombat main.
// mono-blue-artifacts passed 21 windows with Cyclonic Rift held for "an
// opponent's turn" and went from 19 life to 6, and another seat died
// (judged-drain-loop-rift-s3).
//
// With the switch, held removal at an opposing permanent is let go in
// its controller's own turn when the stack holds a trigger of that
// player's from a death payoff whose declared life loss or damage
// reaches each opponent (or a target, Blood Artist's), and the pick is
// such a payoff or a sacrifice outlet (an activated row whose whole cost
// sacrifices another creature) of that player's: the outlet is the loop's
// engine and the payoff its damage. Killing either doesn't counter the
// triggers already on the stack (CR 113.7a), but it stops the next
// sacrifice from adding more. A drain of the bot's teammate's, one with
// no trigger on the stack, and the bot's own keep the hold.

// drainPunisherFiring reports whether opposing permanent c is a drain
// payoff or a sacrifice outlet of a player whose death-payoff drain is on
// the stack now, in that player's turn.
func (st *state) drainPunisherFiring(cfg Config, c *protocol.CardView) bool {
	if !cfg.DrainReleasesHold || c == nil || c.Controller == st.me || st.mate(c.Controller) || c.Unimplemented || st.activeID() != c.Controller {
		return false
	}
	if drainPunishes(c) == 0 && !sacrificeOutletRow(c) {
		return false
	}
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.Kind != "triggered" || it.Controller != c.Controller {
			continue
		}
		if drainPunishes(st.bf[it.SourceCardID]) > 0 {
			return true
		}
	}
	return false
}

// drainPunishes is the life loss and damage c's declared death payoffs
// take from an opponent of its controller per death.
func drainPunishes(c *protocol.CardView) int {
	if c == nil || c.Unimplemented {
		return 0
	}
	n := 0
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind != "triggered" || r.Purpose == nil || !r.Purpose.DeathPayoff {
			continue
		}
		n += max(r.Purpose.LoseLifeEachOpponent, 0) + max(r.Purpose.DamageEachOpponent, 0)
		if r.Purpose.Targets != nil {
			for _, t := range *r.Purpose.Targets {
				n += max(t.LifeLoss, 0) + max(t.Damage, 0)
			}
		}
	}
	return n
}

// sacrificeOutletRow reports whether c has an activated row whose whole
// cost sacrifices another creature.
func sacrificeOutletRow(c *protocol.CardView) bool {
	for i := range c.AbilityRows {
		if c.AbilityRows[i].SacrificeOutlet {
			return true
		}
	}
	return false
}

// stoppedDrain is the price of the life the loop on the stack would
// still take from the bot that cast m stops, by removing the drain
// payoff or the sacrifice outlet it picks: each death drains the
// controller's payoffs' total (the pick's own, for a payoff), once for
// each other creature of theirs left to sacrifice, priced at
// LifeCostValue and capped at the bot's life. 0 for any other move, or
// with the switch off. Such a cast is credited it, and KeepBestPick moves
// it only to a held pick worth InCombatPickRatio times as much, as for
// #10060's reflected fight (held_pick.go).
func (p *Policy) stoppedDrain(st *state, m legal.Move) float64 {
	if !p.cfg.DrainReleasesHold || m.Kind != legal.KindCast || len(st.view.StackItems) == 0 || st.myEval == nil {
		return 0
	}
	cp := decode[castParams](m.Params)
	card := castFaceOf(st.castSource(cp.InstanceID), cp.Face)
	if card == nil {
		return 0
	}
	loss := 0
	for _, t := range spellTargets(card, cp) {
		c := st.bf[t.ID]
		if t.Kind != "card" || !removalPick(card, cp, t) || !st.drainPunisherFiring(p.cfg, c) {
			continue
		}
		per, fodder, outlets := 0, 0, 0
		for _, o := range st.bfCards() {
			if o == nil || o.Controller != c.Controller {
				continue
			}
			per += drainPunishes(o)
			if sacrificeOutletRow(o) {
				outlets++
			}
			if isCreature(o) && o.InstanceID != c.InstanceID {
				fodder++
			}
		}
		switch {
		case drainPunishes(c) > 0:
			loss += drainPunishes(c) * fodder
		case outlets == 1:
			loss += per * fodder
		}
	}
	if loss <= 0 {
		return 0
	}
	life := st.myEval.Life
	return st.w.LifeCostValue(life, min(loss, life))
}

// creditStoppedDrain adds stoppedDrain to m's price.
func (p *Policy) creditStoppedDrain(st *state, m legal.Move, v float64, reason string) (float64, string) {
	if s := p.stoppedDrain(st, m); s > 0 {
		return v + s, reason + " (stops a drain looping at me)"
	}
	return v, reason
}
