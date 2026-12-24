package heuristic

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// counter_bullets.go is Config.CounterBulletIsGift (#7347).
//
// A modal spell's "Put a +1/+1 counter on target creature." bullet
// declares no purpose, so its pick was priced by cardTargetValue like
// any pick of a permanent: at an opponent's creature, as removal. data35
// (cube 835104 A, turn 7, ta11c-14-wug): Dromoka's Command's sacrifice
// plus the counter on pin11's Twinblade Assassins priced +9.35, and the
// same sacrifice with the counter on the bot's own Undercover Crocodelf
// +2.20. The pin cast the counter on the Assassins with the fight, so the
// Assassins grew to 6/5 and traded with the 6/6 Crocodelf.
//
// With the switch on, a pick of a creature in a chosen mode whose bullet
// reads "Put a +1/+1 counter (or N +1/+1 counters) on target creature"
// is priced by what the counters add to that creature's body: a gain at
// the bot's own creature (doubled by its counter doublers, Hardened
// Scales aside), and the same gain as a loss at another player's. Its
// removal price is taken back. A bullet the reader does not match keeps
// its price.

var counterBulletRe = regexp.MustCompile(`(?i)^put (a|an|one|two|three|four|five|\d+) \+1/\+1 counters? on target creature\.?$`)

// counterBulletLandsXRe is #7788's bullet (Config.CounterBulletReadsLandX):
// Will of the Sultai's "Put X +1/+1 counters on target creature, where X
// is the number of lands you control. It gains trample until end of
// turn." The fixed-count reader above does not match it, so both of its
// casts in judged55's games (seeds 7855301 and 7855302, round 4) put the
// counters on an opponent's creature, once on a Mossborn Hydra already
// 24/24, priced as removal at +45.63.
var counterBulletLandsXRe = regexp.MustCompile(`(?i)^put x \+1/\+1 counters on target creature, where x is the number of lands you control\.( it gains [a-z, ]+ until end of turn\.)?$`)

var counterBulletWords = map[string]int{"a": 1, "an": 1, "one": 1, "two": 2, "three": 3, "four": 4, "five": 5}

// counterBulletCount is how many +1/+1 counters a bullet's label puts on
// its target, or 0 when the label is not such a bullet.
func counterBulletCount(label string) int {
	m := counterBulletRe.FindStringSubmatch(strings.TrimSpace(label))
	if m == nil {
		return 0
	}
	w := strings.ToLower(m[1])
	if n, ok := counterBulletWords[w]; ok {
		return n
	}
	n, err := strconv.Atoi(w)
	if err != nil || n <= 0 {
		return 0
	}
	return n
}

// counterBulletDelta is what the cast's counter-bullet picks are worth
// less what the ordinary target price gave them, for the caller to add.
func (p *Policy) counterBulletDelta(st *state, card *protocol.CardView, cp castParams, targets []targetRef, entryOf func(targetRef) *protocol.TargetPurposeView) float64 {
	if !p.cfg.CounterBulletIsGift || card == nil || card.Modes == nil || len(cp.Modes) == 0 {
		return 0
	}
	var delta float64
	for _, t := range targets {
		if t.Kind == "player" || !plainPick(entryOf(t)) || t.Mode < 0 || t.Mode >= len(cp.Modes) {
			continue
		}
		opt := cp.Modes[t.Mode]
		if opt < 0 || opt >= len(card.Modes.Options) {
			continue
		}
		label := card.Modes.Options[opt].Label
		n := counterBulletCount(label)
		if n == 0 && p.cfg.CounterBulletReadsLandX && counterBulletLandsXRe.MatchString(strings.TrimSpace(label)) {
			// The lands the bot controls now: a land the same cast
			// returns first only adds to it.
			n = max(st.myLands(""), 1)
		}
		c := st.bf[t.ID]
		if n == 0 || c == nil || !isCreature(c) {
			continue
		}
		gross, _ := p.pricedTargetsGross(st, []targetRef{t}, entryOf, card, card)
		gain := st.counterGain(c, n)
		if c.Controller == st.me {
			delta += gain*float64(st.counterMultiplier()) - gross
		} else {
			delta += -gain - gross
		}
	}
	return delta
}

// counterGain is what n +1/+1 counters add to creature c's body.
func (st *state) counterGain(c *protocol.CardView, n int) float64 {
	grown := *c
	grown.Power += n
	grown.Toughness += n
	return st.w.CreatureValue(&grown) - st.w.CreatureValue(c)
}
