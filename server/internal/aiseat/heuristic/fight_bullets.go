package heuristic

import (
	"regexp"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// fight_bullets.go is Config.FightBulletIsFight (#7456).
//
// A modal spell's "Target creature you control fights target creature you
// don't control." bullet declares no purpose, so its two picks were priced
// like any picks: the bot's fighter at the flat OwnPermanentTarget and the
// other creature as removed, whatever the two powers. data48 (table 13,
// seed 7481302 swapped, turn 6, ta11c-14-wug): Dromoka's Command's
// sacrifice plus Wingmate Roc (3/4) fighting a 5/5 Steelbane Hydra priced
// +8.07, the same as with a 3/2 or a 1/1 fighting it. The Roc died and the
// Hydra lived.
//
// With the switch on, the bullet's two picks are priced as the fight
// (fightValue, CR 701.14a: each deals damage equal to its power to the
// other): the kill when the fighter's power kills the other creature, less
// the fighter when the other's power kills it back, nothing for a fight
// that kills neither. The bullets resolve in printed order (CR 608.2c), so a
// +1/+1 counter bullet printed before the fight grows its pick first.

var fightBulletRe = regexp.MustCompile(`(?i)^target creature you control fights (up to one )?(another target creature|other target creature|target creature (you don't control|an opponent controls))\.?(\s*\(.*\))?$`)

// isFightBullet reports whether a mode's label is a two-pick fight.
func isFightBullet(label string) bool {
	return fightBulletRe.MatchString(strings.TrimSpace(label))
}

// fightBulletDelta is what the cast's fight-bullet picks are worth as a
// fight less what the ordinary target price gave them, for the caller to
// add.
func (p *Policy) fightBulletDelta(st *state, card *protocol.CardView, cp castParams, targets []targetRef, entryOf func(targetRef) *protocol.TargetPurposeView) float64 {
	if !p.cfg.FightBulletIsFight || card == nil || card.Modes == nil || len(cp.Modes) == 0 {
		return 0
	}
	var delta float64
	for mi, opt := range cp.Modes {
		if opt < 0 || opt >= len(card.Modes.Options) || !isFightBullet(card.Modes.Options[opt].Label) {
			continue
		}
		var picks []targetRef
		for _, t := range targets {
			if t.Mode == mi {
				picks = append(picks, t)
			}
		}
		if len(picks) != 2 || !plainPick(entryOf(picks[0])) || !plainPick(entryOf(picks[1])) {
			continue
		}
		fighter, other := picks[0], picks[1]
		if other.Slot < fighter.Slot {
			fighter, other = other, fighter
		}
		f, o := st.bf[fighter.ID], st.bf[other.ID]
		if fighter.Kind == "player" || other.Kind == "player" || f == nil || o == nil || !isCreature(f) || !isCreature(o) {
			continue
		}
		// CR 608.2c: a counter bullet printed earlier has resolved.
		fg, og := *f, *o
		for mj, optj := range cp.Modes {
			if optj < 0 || optj >= opt || optj >= len(card.Modes.Options) || mj == mi {
				continue
			}
			n := counterBulletCount(card.Modes.Options[optj].Label)
			if n == 0 {
				continue
			}
			for _, t := range targets {
				if t.Mode != mj {
					continue
				}
				switch t.ID {
				case f.InstanceID:
					fg.Power += n * st.counterMultiplierFor(f)
					fg.Toughness += n * st.counterMultiplierFor(f)
				case o.InstanceID:
					og.Power += n * st.counterMultiplierFor(o)
					og.Toughness += n * st.counterMultiplierFor(o)
				}
			}
		}
		fv, ok := p.fightValueAgainst(st, &fg, &og, other)
		if !ok {
			continue
		}
		gross, _ := p.pricedTargetsGross(st, picks, entryOf, card, card)
		delta += fv - gross
	}
	return delta
}

// counterMultiplierFor is how many counters c gets for one: the bot's
// doublers count only on its own creatures.
func (st *state) counterMultiplierFor(c *protocol.CardView) int {
	if c.Controller == st.me {
		return st.counterMultiplier()
	}
	return 1
}

// fightValueAgainst is fightValue with the other creature's body as
// given (grown by an earlier counter bullet) rather than as on the
// battlefield.
func (p *Policy) fightValueAgainst(st *state, src, other *protocol.CardView, t targetRef) (float64, bool) {
	orig := st.bf[t.ID]
	if orig == nil {
		return 0, false
	}
	st.bf[t.ID] = other
	defer func() { st.bf[t.ID] = orig }()
	return p.fightValue(st, src, []targetRef{t})
}
