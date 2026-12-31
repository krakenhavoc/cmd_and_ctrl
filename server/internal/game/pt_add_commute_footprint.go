package game

import "github.com/google/uuid"

// pt_add_commute_footprint.go — #8722: a +1/+1 counter beside a pump or
// another +1/+1 counter on one creature, and beside fixed damage that
// creature deals, leaves the same game in either order.

// ptAddSteps are the steps that do nothing to a permanent but add to its
// power and toughness in layer 7c (CR 613.4c): a positive +N/+N until end
// of turn (pumpOnlySteps) or N +1/+1 counters on their source, on each
// creature their controller controls, on their target or on the entering
// creature. A counter emits EventCounterPlaced, which the reactor rules
// read apart.
var ptAddSteps = map[FootprintKind]bool{
	FootprintPumpSource: true, FootprintPumpObject: true, FootprintPumpOtherAttackers: true,
	FootprintCounterOnSource: true, FootprintCounterOnEachCreature: true, FootprintCounterOnTargets: true,
	FootprintCounterOnSubject: true,
}

// playerOnlyStep reports a step that touches only players: a draw, a
// printed gain or loss of life. A gain whose amount is read off the
// triggering creature reads that creature, so it is not one.
func playerOnlyStep(s FootprintStep) bool {
	switch s.Kind {
	case FootprintDraw, FootprintLoseLife, FootprintLoseLifeEachOpponent, FootprintTargetPlayerLosesLife:
		return true
	case FootprintGainLife:
		return !s.AmountFromSubject && !s.AmountFromTarget
	}
	return false
}

// ptAddOnlyAccess reports an item that adds to power and toughness and
// otherwise touches only players: The Great Henge's counter on the
// entering creature and its draw, Griffin Protector's +1/+1, Cathars'
// Crusade. A counter step must be of N +1/+1 counters.
func ptAddOnlyAccess(a *triggerAccess) bool {
	if len(a.steps) == 0 || a.rules {
		return false
	}
	adds := false
	for _, s := range a.steps {
		switch {
		case pumpOnlyStep(s):
			adds = true
		case ptAddSteps[s.Kind]:
			if s.Counter != CounterPlusOne || s.N <= 0 {
				return false
			}
			adds = true
		case playerOnlyStep(s):
		default:
			return false
		}
	}
	return adds
}

// ptAddsCommuteOn reports two items that each only add to id's power and
// toughness (ptAddOnlyAccess): Cathars' Crusade's counter beside Griffin
// Protector's +1/+1 or Beast-Kin Ranger's +1/+0, or beside The Great
// Henge's counter on the entering creature. A pump and a +1/+1 counter
// both add in layer 7c, so the creature ends the same in either order (CR
// 613.4c), and neither lowers its toughness, so nothing dies between
// them. A creature whose own abilities read its counters or its power is
// rules-bearing (rules, pumpRules), a static that turns on at a count is
// ownCounterThresholdCrossedLocked's, and a counter watcher is a reactor,
// all read apart. It widens pumpsCommuteOn (#8683) and
// plusCountersCommuteOn (#8709) to a mix of the two.
func ptAddsCommuteOn(a, b *triggerAccess, id uuid.UUID) bool {
	return a.writes[id] && b.writes[id] && ptAddOnlyAccess(a) && ptAddOnlyAccess(b)
}

// fixedPlayerDamageStep reports a step that deals a printed amount of
// damage to players from the item's source: its source's power is not
// read. What the damage does past its amount (CR 120.3) turns on the
// source's abilities, lifelink, infect, wither and toxic, not on its power
// or toughness.
func fixedPlayerDamageStep(s FootprintStep) bool {
	switch s.Kind {
	case FootprintDamageEachOpponent:
		return !s.AmountFromSourcePower && s.AmountFromDevotion == ""
	case FootprintDamageController, FootprintDamageAttackedPlayer, FootprintDamageTargetPlayer:
		return true
	}
	return false
}

// fixedDamageOnlyAccess reports an item whose only read of a permanent is
// its own source as the printed damage's source: Witty Roastmaster's and
// Agate Instigator's 1 damage to each opponent.
func fixedDamageOnlyAccess(b *triggerAccess) bool {
	if len(b.steps) == 0 || b.rules || len(b.writes) > 0 {
		return false
	}
	deals := false
	for _, s := range b.steps {
		switch {
		case fixedPlayerDamageStep(s):
			deals = true
		case playerOnlyStep(s):
		default:
			return false
		}
	}
	return deals
}

// ptAddBesideFixedDamageLocked reports a, which only adds to id's power
// and toughness, beside b, which only deals printed damage to players
// from id (#8722): Cathars' Crusade beside Witty Roastmaster. The damage
// reads its source for lifelink, infect, wither and toxic, never for its
// power, so a counter or a
// pump changes nothing it deals, unless a static on the board could
// grant one of those abilities to a creature that changes
// (traitStaticInPlayLocked).
//
// Caller must hold g.mu.
func (g *Game) ptAddBesideFixedDamageLocked(a, b *triggerAccess, id uuid.UUID) bool {
	if b.source != id || !a.writes[id] || !b.reads[id] || !ptAddOnlyAccess(a) || !fixedDamageOnlyAccess(b) {
		return false
	}
	_, open := g.traitStaticInPlayLocked()
	return !open
}
