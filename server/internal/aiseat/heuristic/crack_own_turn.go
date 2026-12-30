package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// crack_own_turn.go — #10156: the crack-back counts what an opponent
// attacks with only on its own turn, and the damage that attack's own
// trigger deals.
//
// Seed 3320208, round 9: heuristic2 on 5 life raced with both its free
// creatures because the crack-back read 2 ("crack-back 2 < my 5"). The
// next seat had Bello, Bard of the Brambles and Rolling Hamsphere. Bello
// makes his controller's artifacts and enchantments of mana value 4 or
// greater 4/4 creatures with haste during that controller's turn, and on
// no other, so the Hamsphere was never in the read. Its attack makes three
// Hamsters and then deals X to any target, X the Hamsters, 6 that turn:
// lethal at 5 whatever blocks.
//
// The catalog declares both. A permanent with Purpose.OwnTurnAnimates
// (ownTurnAnimated) adds its controller's matching noncreature permanents
// to that seat's attackers as the creatures they become, so every reader
// of grownTeam sees them. A self_attacks row with
// Purpose.DamageAnyTargetPerType (attackTriggerCrack) adds its count, the
// row's own tokens included, to the race's crack-back and to each
// opponent's swing in the reserve's (crackSwingOf), aimed at the bot: the
// crack-back errs toward "this can kill me". Both ride
// Config.CrackBackTeamGrowth, the switch for what an opposing team
// becomes on its next turn.

// ownTurnAnimated is theirs plus the noncreature permanents of seat's
// that a permanent of seat's declaring OwnTurnAnimates makes creatures on
// seat's next turn, each as the creature it becomes. A source or a
// permanent in gone is not there. Copies: the view is not touched.
func (st *state) ownTurnAnimated(seat string, theirs []*protocol.CardView, gone ...map[string]bool) []*protocol.CardView {
	if !st.crackGrowth || !st.crackOwnTurn || st.view == nil {
		return theirs
	}
	isGone := func(id string) bool {
		return slices.ContainsFunc(gone, func(m map[string]bool) bool { return m[id] })
	}
	var an *protocol.OwnTurnAnimationView
	for i := range st.view.Battlefield.Cards {
		src := &st.view.Battlefield.Cards[i]
		if src.Controller != seat || src.Unimplemented || src.Purpose == nil || src.Purpose.OwnTurnAnimates == nil || isGone(src.InstanceID) {
			continue
		}
		if a := src.Purpose.OwnTurnAnimates; an == nil || a.Power+a.Toughness > an.Power+an.Toughness {
			an = a
		}
	}
	if an == nil {
		return theirs
	}
	out := theirs
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != seat || isCreature(c) || isGone(c.InstanceID) || !ownTurnAnimates(c, an) {
			continue
		}
		if len(out) == len(theirs) {
			out = slices.Clone(theirs)
		}
		out = append(out, ownTurnCreature(c, an))
	}
	return out
}

// ownTurnAnimates reports whether an makes c a creature: a non-Equipment
// artifact or a non-Aura enchantment of mana value an.MinManaValue or more.
func ownTurnAnimates(c *protocol.CardView, an *protocol.OwnTurnAnimationView) bool {
	if isLand(c) || manaValueOnBattlefield(c) < an.MinManaValue {
		return false
	}
	return isArtifact(c) && !isEquipment(c) || isType(c, "enchantment") && !isType(c, "aura")
}

// ownTurnCreature is c as an makes it: a creature of an's base size with an's
// keywords. The base is set in layer 7b, so what the view already adds
// to a Vehicle's printed size (Rolling Hamsphere's +1/+1 for each Hamster)
// stays: the bigger of the two is read, which errs toward the bigger hit.
func ownTurnCreature(c *protocol.CardView, an *protocol.OwnTurnAnimationView) *protocol.CardView {
	a := crewedVehicle(c)
	a.Power, a.Toughness = max(a.Power, an.Power), max(a.Toughness, an.Toughness)
	a.Abilities = append(slices.Clone(a.Abilities), an.Keywords...)
	a.Tapped = false
	return a
}

// attackTriggerCrack is the damage the attack triggers of theirs, the
// opposing attackers, deal any target as they resolve
// (DamageAnyTargetPerType), all of it read as aimed at the bot. Each
// counts its attacker's controller's permanents of the subtype outside
// gone, plus the creature tokens the row makes first.
func (st *state) attackTriggerCrack(theirs []*protocol.CardView, gone ...map[string]bool) int {
	if !st.crackGrowth || !st.crackOwnTurn || st.view == nil {
		return 0
	}
	dmg := 0
	for _, a := range theirs {
		if a.Unimplemented {
			continue
		}
		for ri := range a.AbilityRows {
			r := &a.AbilityRows[ri]
			pp := r.Purpose
			if r.Kind != "triggered" || pp == nil || pp.Fires != "self_attacks" || pp.DamageAnyTargetPerType == "" {
				continue
			}
			n := pp.CreatureTokens
			for i := range st.view.Battlefield.Cards {
				c := &st.view.Battlefield.Cards[i]
				if c.Controller == a.Controller && isType(c, pp.DamageAnyTargetPerType) &&
					!slices.ContainsFunc(gone, func(m map[string]bool) bool { return m[c.InstanceID] }) {
					n++
				}
			}
			dmg += n
		}
	}
	return dmg
}
