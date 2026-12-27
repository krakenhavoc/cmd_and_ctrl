package heuristic

import (
	"regexp"
	"strconv"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// combat_picks.go is Config.DamagePicksReadCombat (#7099): what else
// is about to hit the pick of one of the bot's triggers or copies.
//
//   - Damage at the player the bot's swing is killing with nothing to
//     spare is worth the margin it adds, and the kill when the swing falls
//     short by no more than that: Raging Regisaur's 1 damage at the seat
//     on 18 facing 22 trample through two chump blocks
//     (judged-190a01a9-1374-s0).
//   - Storm's copies are aimed one at a time, but every copy still to be
//     aimed has its own prompt in the view, so a copy reads the damage the
//     others can add (judged-92088670-2244-s1).
//   - A -1/-1 counter on an opponent's creature is worth the creature when
//     it kills it and the power and toughness it takes when it does not:
//     Persistent Constrictor's goes on the 2/1, not the 4/3
//     (judged-9f2bab54-1650-s1).

// opposingShrink matches a trigger that puts n -1/-1 counters on a creature
// that is not said to be its controller's.
var opposingShrink = regexp.MustCompile(`(?:^|[ ,])(?:(a|one|two|three|four) )?-1/-1 counters? on (?:up to one )?(?:other )?(?:target )?creature(?: they control| an opponent controls| you don't control)?$`)

// killMarginShare is the share of LethalBonus that damage at a player is
// worth when the swing is lethal with less than that damage to spare.
const killMarginShare = 0.2

// killMargin is what the damage of a trigger whose whole text is "N damage
// to any target" adds to the bot's swing at the players it picks, before
// blocks are declared.
func (p *Policy) killMargin(st *state, ch *protocol.PendingChoiceView, targets []targetRef) float64 {
	if !p.cfg.DamagePicksReadCombat || !st.myTurn || st.step != "declare_attackers" || ch == nil {
		return 0
	}
	src := st.bf[ch.Source]
	if src == nil || src.Controller != st.me {
		return 0
	}
	n := 0
	if m := plainDamageLabel.FindStringSubmatch(outcomeLabel(ch, src)); m != nil {
		n, _ = strconv.Atoi(m[1])
	}
	if n <= 0 {
		return 0
	}
	var v float64
	for _, t := range targets {
		e := st.evals[t.ID]
		if t.Kind != "player" || t.ID == st.me || e == nil || e.Life <= n || e.NoDamage {
			continue
		}
		var swing []*protocol.CardView
		for i := range st.view.Battlefield.Cards {
			if c := &st.view.Battlefield.Cards[i]; c.Controller == st.me && c.AttackingTarget == t.ID {
				swing = append(swing, c)
			}
		}
		if len(swing) == 0 {
			continue
		}
		through := unblockedPower(st, t.ID, swing, defenderBlockers(st, t.ID))
		switch {
		case through >= e.Life && through < e.Life+n:
			v += killMarginShare * p.cfg.LethalBonus
		case through < e.Life && through+n >= e.Life:
			v += p.cfg.LethalBonus
		}
	}
	return v
}

// copiesToAim is how many copies of the spell ch asks about are still to
// be given targets, this one among them.
func (st *state) copiesToAim(cfg Config, ch *protocol.PendingChoiceView) int {
	if !cfg.DamagePicksReadCombat {
		return 1
	}
	n := 0
	for i := range st.view.PendingChoices {
		o := &st.view.PendingChoices[i]
		if o.Kind == ch.Kind && o.Source == ch.Source && o.Chooser == ch.Chooser && o.Reason == ch.Reason {
			n++
		}
	}
	return max(n, 1)
}

// opposingShrinkValue prices the picks of a trigger of the bot's own that
// puts -1/-1 counters on them, when its row declares no target entry.
func (p *Policy) opposingShrinkValue(st *state, ch *protocol.PendingChoiceView, src *protocol.CardView, label string, targets []targetRef) (float64, bool) {
	if !p.cfg.DamagePicksReadCombat || triggerRowTargets(src, ch.SharedTargetKey) != nil {
		return 0, false
	}
	m := opposingShrink.FindStringSubmatch(label)
	if m == nil {
		return 0, false
	}
	n := map[string]int{"": 1, "a": 1, "one": 1, "two": 2, "three": 3, "four": 4}[m[1]]
	var v float64
	for _, t := range targets {
		c := st.bf[t.ID]
		if t.Kind == "player" || c == nil || !isCreature(c) {
			return 0, false
		}
		loss := p.shrinkLoss(st, c, n)
		switch {
		case c.Controller == st.me || p.teamLossCard(st, c): // #8620
			v -= loss
		case c.Toughness-n <= 0 || !hasKeyword(c, "indestructible") && c.DamageMarked >= c.Toughness-n:
			v += st.threatRemovalValue(p.cfg, c, st.w.CreatureValue(c)+st.engineGrowth(p.cfg, c))
		default:
			v += p.goadedShrinkLoss(st, c, n) * p.cfg.RemovalConfidence * st.removalBoost(p.cfg, c)
		}
	}
	return v, true
}
