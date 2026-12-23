package heuristic

import (
	"regexp"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// fight_bullets.go is Config.PriceFightBullets (#7456).
//
// A modal spell's "Target creature you control fights target creature
// you don't control." bullet declares no purpose, so its two picks were
// priced as any picks: the bot's own fighter at the flat
// OwnPermanentTarget, and the other creature as removed
// (cardTargetValue), whatever the two powers. data48 (table 13, seed
// 7481302 B, turn 6, ta11c-14-wug): Dromoka's Command's sacrifice plus a
// fight priced +8.07 with Wingmate Roc 3/4, Tireless Provisioner 3/2 or
// Prosperous Innkeeper 1/1 into a 5/5 Steelbane Hydra alike. None can kill
// it, and each dies to it. The bot cast the Roc's fight, and the Roc died.
//
// With the switch on, such a bullet's picks are priced by fightValue,
// as a trigger's fight is (target_outcomes.go, #6763; CR 701.14a: each
// deals damage equal to its power to the other): the kill when the
// fighter's power kills the other creature, less the fighter when the
// other's power kills it back. A fight that kills neither is worth
// nothing. A +1/+1 counter bullet of the same cast that comes earlier in
// printed order resolves first (CR 608.2c), so its counters are on its
// pick when the fight is dealt. A bullet the reader does not match keeps
// its price.

var fightBulletRe = regexp.MustCompile(`(?i)^target creature you control fights target creature you don't control\.?$`)

// fightBulletOption reports whether option opt of a modal card is the
// two-pick fight bullet.
func fightBulletOption(card *protocol.CardView, opt int) bool {
	if card == nil || card.Modes == nil || opt < 0 || opt >= len(card.Modes.Options) {
		return false
	}
	return fightBulletRe.MatchString(strings.TrimSpace(card.Modes.Options[opt].Label))
}

// castOption is the modal option the cast's pick t answers, or -1.
func castOption(card *protocol.CardView, cp castParams, t targetRef) int {
	if card == nil || card.Modes == nil || t.Mode < 0 || t.Mode >= len(cp.Modes) {
		return -1
	}
	return cp.Modes[t.Mode]
}

// fightBulletPick reports whether pick t answers a fight bullet the
// switch prices, so that wasted_targets.go leaves its price to this file.
func (p *Policy) fightBulletPick(card *protocol.CardView, cp castParams, t targetRef) bool {
	return p.cfg.PriceFightBullets && t.Kind == "card" && fightBulletOption(card, castOption(card, cp, t))
}

// fightBulletDelta is what the cast's fight bullets are worth less what
// the ordinary target price gave their picks, for the caller to add.
func (p *Policy) fightBulletDelta(st *state, card *protocol.CardView, cp castParams, targets []targetRef, entryOf func(targetRef) *protocol.TargetPurposeView) float64 {
	if !p.cfg.PriceFightBullets || card == nil || card.Modes == nil || len(cp.Modes) == 0 {
		return 0
	}
	var delta float64
	for occ, opt := range cp.Modes {
		if !fightBulletOption(card, opt) {
			continue
		}
		var mine, theirs *targetRef
		for i := range targets {
			t := &targets[i]
			if t.Mode != occ || t.Kind != "card" {
				continue
			}
			switch t.Slot {
			case 0:
				mine = t
			case 1:
				theirs = t
			}
		}
		if mine == nil || theirs == nil || !plainPick(entryOf(*mine)) || !plainPick(entryOf(*theirs)) {
			continue
		}
		fighter, victim := st.bf[mine.ID], st.bf[theirs.ID]
		if fighter == nil || victim == nil || !isCreature(fighter) || !isCreature(victim) ||
			fighter.Controller != st.me || victim.Controller == st.me {
			continue
		}
		// The counters an earlier bullet puts on either creature.
		fighter = grownBy(fighter, earlierCounters(card, cp, targets, occ, fighter.InstanceID))
		grownVictim := grownBy(victim, earlierCounters(card, cp, targets, occ, victim.InstanceID))
		fv, ok := p.fightValueAgainst(st, fighter, theirs, grownVictim)
		if !ok {
			continue
		}
		gross, _ := p.pricedTargetsGross(st, []targetRef{*mine, *theirs}, entryOf, card, card)
		delta += fv - gross
	}
	return delta
}

// earlierCounters is how many +1/+1 counters the cast's counter bullets
// chosen before occurrence occ put on creature id.
func earlierCounters(card *protocol.CardView, cp castParams, targets []targetRef, occ int, id string) int {
	n := 0
	for _, t := range targets {
		if t.ID != id || t.Mode < 0 || t.Mode >= occ || t.Mode >= len(cp.Modes) {
			continue
		}
		opt := cp.Modes[t.Mode]
		if opt < 0 || opt >= len(card.Modes.Options) {
			continue
		}
		n += counterBulletCount(card.Modes.Options[opt].Label)
	}
	return n
}

// grownBy is c with n +1/+1 counters more, or c itself when n is 0.
func grownBy(c *protocol.CardView, n int) *protocol.CardView {
	if n <= 0 {
		return c
	}
	g := *c
	g.Power += n
	g.Toughness += n
	return &g
}

// fightValueAgainst is fightValue for one fight whose other creature is
// seen as victim (it may carry an earlier bullet's counters): the kill
// when fighter's power kills it, less fighter when victim's power kills
// fighter back.
func (p *Policy) fightValueAgainst(st *state, fighter *protocol.CardView, t *targetRef, victim *protocol.CardView) (float64, bool) {
	if victim.Power == st.bf[t.ID].Power && victim.Toughness == st.bf[t.ID].Toughness {
		return p.fightValue(st, fighter, []targetRef{*t})
	}
	// An earlier bullet grew the other creature: read the exchange on
	// the grown body, the kill at what it is worth now.
	var v float64
	if damageKills(fighter, victim, max(fighter.Power, 0)) {
		v += st.cardTargetValue(p.cfg, t.ID) * p.cfg.RemovalConfidence
	}
	if damageKills(victim, fighter, max(victim.Power, 0)) {
		v -= st.w.CreatureValue(fighter)
	}
	if p.cfg.PriceFightChains {
		// #6763 (fight_chain.go): the enrage and death triggers.
		v += p.fightChain(st, fighter, victim, map[string]bool{t.ID: true}, fightChainDepth)
	}
	return v, true
}
