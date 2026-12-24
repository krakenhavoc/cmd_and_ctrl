package heuristic

import (
	"cmp"
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// typed_enter_triggers.go is Config.PriceTypedEnterTriggers (#7317): a
// creature cast is also worth the bot's own enter triggers that need a
// creature type the card has.
//
// In judged-7edad8b7-1886-s0 (#3615 judged31) Coercive Recruiter ("Whenever
// this creature or another Pirate you control enters, gain control of
// target creature until end of turn...") was on the battlefield, an
// opponent had a 17-power Necrogoyf, and the bot cast Deeproot Historian,
// a Merfolk, over Gemcutter Buccaneer, a Pirate.
//
// A `creature_enter_payoff` now names the type (`creature_subtype`).
// castEnterPayoffs (cast_enter_payoff.go) prices such a row beside the ones
// any creature fires, when the card's type line has the type and it is not
// cast face down. When the row's target entry `threatens`, it is worth the
// best threatenValue among the opposing creatures it can take.
//
// The other readers of a creature-enter payoff do not know the entering
// creature's types, so they take untypedEnterPayoff and skip these rows.

// enterStealPicks is how many opposing creatures, the most powerful first,
// enterStealValue prices a swing with: each one builds two states.
const enterStealPicks = 4

// untypedEnterPayoff is row purpose pp's creature-enter payoff when every
// creature that enters fires it. Nil when it declares none, or one that
// needs a creature subtype.
func untypedEnterPayoff(pp *protocol.PurposeView) *protocol.CreatureEnterPayoffView {
	if pp == nil || pp.CreatureEnterPayoff == nil || pp.CreatureEnterPayoff.CreatureSubtype != "" {
		return nil
	}
	return pp.CreatureEnterPayoff
}

// castFaceDown reports a cast face down: a 2/2 with no subtypes (CR
// 708.2a).
func castFaceDown(cp castParams) bool {
	switch cp.AlternativeCost {
	case "morph", "megamorph", "disguise":
		return true
	}
	return false
}

// firesTyped reports whether card, entering from the cast cp, has the
// creature subtype payoff l needs.
func firesTyped(l *protocol.CreatureEnterPayoffView, card *protocol.CardView, cp castParams) bool {
	return !castFaceDown(cp) && hasSubtypeWord(card, strings.ToLower(l.CreatureSubtype))
}

// threatensPick reports a purpose with a target entry that steals its pick
// until end of turn.
func threatensPick(pp *protocol.PurposeView) bool {
	return pp.Targets != nil && slices.ContainsFunc(*pp.Targets, func(e protocol.TargetPurposeView) bool { return e.Threatens })
}

// enterStealValue is the best threatenValue among the opposing creatures
// a trigger of the bot's could take once m is paid for. Never negative.
func (p *Policy) enterStealValue(st *state, m legal.Move, cp castParams) float64 {
	spent, cards := st.moveManaCost(m), 0
	if slices.ContainsFunc(st.seat.Hand.Cards, func(h protocol.CardView) bool { return h.InstanceID == cp.InstanceID }) {
		cards = 1
	}
	var picks []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller == st.me || !isCreature(c) || hasKeyword(c, "hexproof") || hasKeyword(c, "shroud") ||
			slices.ContainsFunc(c.Abilities, func(k string) bool { return strings.HasPrefix(strings.ToLower(k), "protection") }) ||
			st.wardUnpayableAfter(c, p.cfg.FaceDownWard, spent, cards) {
			continue
		}
		picks = append(picks, c)
	}
	slices.SortStableFunc(picks, func(a, b *protocol.CardView) int { return cmp.Compare(combatPower(b), combatPower(a)) })
	best := 0.0
	entry := &protocol.TargetPurposeView{Threatens: true}
	for _, c := range picks[:min(len(picks), enterStealPicks)] {
		if v, ok := p.threatenValue(st, targetRef{Kind: "card", ID: c.InstanceID}, entry); ok {
			best = max(best, v)
		}
	}
	return best
}
