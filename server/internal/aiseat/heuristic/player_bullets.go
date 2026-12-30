package heuristic

import (
	"regexp"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// player_bullets.go is Config.PlayerBulletHelpsPick (#7451).
//
// A modal spell's "Target player gains X life, where X is the greatest
// power among creatures they control." bullet declares no purpose, so
// targetsValue priced its player pick as damage at that player: a gain at
// an opponent was worth what burning them is, and one at the bot cost the
// self-target penalty. data49 (blc-squirreled-away, lcc-explorers-of-the-
// deep, mkc-deep-clue-sea, dsc-jump-scare; seed 7490328 B, turn 3): the
// bot, with no creature of its own, cast Inscription of Abundance's life
// at the opponent controlling Plaguecrafter and Morska (+1.80), over
// Brainstorm and over passing.
//
// With the switch on, a player pick in a chosen mode whose clause is
// declared Beneficial (game.TargetSpec.Beneficial, read from the mode's
// legal_targets) or whose bullet reads "target player gains N life" (or
// X, where X is the greatest power among creatures they control) is
// priced by the life it gives: at the bot, Weights.Life a point; at
// another player, the same as a cost. A Beneficial pick the reader
// cannot count is worth nothing at the bot and the damage price as a
// cost at an opponent. Its damage price is taken back.

var gainBulletRe = regexp.MustCompile(`^target player gains (a|an|one|two|three|four|five|\d+|x) life`)

// gainBulletAmount reads the life a bullet's label gives its player
// pick: known is false when the bullet is not a gain or its X is one the
// reader cannot count.
func (st *state) gainBulletAmount(label, player string) (life int, gain, known bool) {
	text := strings.ToLower(strings.TrimSpace(label))
	m := gainBulletRe.FindStringSubmatch(text)
	if m == nil {
		return 0, false, false
	}
	if m[1] != "x" {
		return bulletCount(m[1]), true, true
	}
	if !strings.Contains(text, "x is the greatest power among creatures they control") {
		return 0, true, false
	}
	for _, c := range st.bfCards() {
		if c.Controller == player && isCreature(c) && c.Power > life {
			life = c.Power
		}
	}
	return life, true, true
}

// playerBulletDelta is what the cast's helping player picks are worth
// less what the ordinary target price gave them, for the caller to add.
func (p *Policy) playerBulletDelta(st *state, card *protocol.CardView, cp castParams, targets []targetRef, entryOf func(targetRef) *protocol.TargetPurposeView) float64 {
	if !p.cfg.PlayerBulletHelpsPick || card == nil || card.Modes == nil || len(cp.Modes) == 0 {
		return 0
	}
	var delta float64
	for _, t := range targets {
		if t.Kind != "player" || !plainPick(entryOf(t)) || t.Mode < 0 || t.Mode >= len(cp.Modes) {
			continue
		}
		opt := cp.Modes[t.Mode]
		if opt < 0 || opt >= len(card.Modes.Options) {
			continue
		}
		o := &card.Modes.Options[opt]
		life, gain, known := st.gainBulletAmount(o.Label, t.ID)
		if !gain && !clauseBeneficial(o.LegalTargets, o.Clauses, t.Slot) {
			continue
		}
		gross, _ := p.pricedTargetsGross(st, []targetRef{t}, entryOf, card, card)
		var v float64
		switch {
		case known && t.ID == st.me:
			v = st.w.Life * float64(life)
		case known:
			v = -st.w.Life * float64(life)
		case t.ID != st.me:
			// A help the reader cannot count, given away.
			v = -p.cfg.DamageToPlayer
		}
		delta += v - gross
	}
	return delta
}
