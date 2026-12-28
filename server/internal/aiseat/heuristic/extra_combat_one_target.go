package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// extra_combat_one_target.go is Config.PriceOneTargetUntaps (#8300): Seize
// the Day's "Untap target creature. After this main phase, there is an
// additional combat phase followed by an additional main phase."
//
// Who attacks in the added combat is every creature of the bot's still
// untapped (it stayed home, or has vigilance) plus the one the cast
// untaps. Cast before the turn's first combat, the untap has nothing to
// do and the creatures that swing in the added combat are tapped for the
// turn's own, so it adds nothing and waits: after combat the same
// creatures swing, and the target as well. The cast's target comes from
// the move (purposeSet.untapTarget); an opponent's creature adds no
// attacker. Priced through extraCombatValue's attack sum, with
// LethalBonus when it kills a seat. Off, the cast keeps the mana-value
// proxy and SpellFloor, as before.

// oneUntapTarget is the card a `one_target` cast names, or "".
func oneUntapTarget(ps purposeSet, targets []targetRef) string {
	if ps.extraCombatAttackers != extraCombatOneTarget {
		return ""
	}
	for _, t := range targets {
		if t.Kind == "card" {
			return t.ID
		}
	}
	return ""
}

// oneTargetAttackers is who can attack in a `one_target` combat with
// target untapped: nil before combat. With no target named, the best of
// the bot's tapped creatures stands in for it.
func (st *state) oneTargetAttackers(target string) []*protocol.CardView {
	if st.step != "postcombat_main" {
		return nil
	}
	able := func(c *protocol.CardView) bool {
		return c.Controller == st.me && isCreature(c) && (!c.SummoningSick || hasKeyword(c, "haste")) &&
			!hasKeyword(c, "defender") && combatPower(c) > 0
	}
	var out []*protocol.CardView
	var best *protocol.CardView
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if !able(c) {
			continue
		}
		switch {
		case !c.Tapped:
			out = append(out, readied(c))
		case target != "" && c.InstanceID == target:
			out = append(out, readied(c))
		case target == "" && (best == nil || combatPower(c) > combatPower(best)):
			best = c
		}
	}
	if best != nil {
		out = append(out, readied(best))
	}
	return out
}
