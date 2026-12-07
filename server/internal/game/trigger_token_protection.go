package game

import "github.com/google/uuid"

// trigger_token_protection.go — "Triggered abilities you control can't
// cause you to sacrifice or exile creature tokens you control" (The
// Master, Multiplied, #6099).
//
// Read live off the battlefield, keyed by CatalogAbilityKey and never
// stored (the OpponentEffectProtection pattern): two sources compose,
// one leaving cannot revoke the other, and a permanent that lost its
// abilities protects nothing.
//
// WHO CAUSES IT. The cause is resolutionCauseLocked's: the stack item
// whose resolution is open (Game.resolving), or the cause a keyed prompt
// carries once that resolution has closed (MoveCause.Triggered, kept on
// PendingChoice.PayCauseTriggered). The bar applies only when that item
// is a TRIGGERED ability (StackItemTriggered: a delayed trigger, a
// reflexive one and myriad's end-of-combat exile included) and its
// controller is the token's controller. A spell, an activated ability,
// an opponent's trigger and a state-based action are not covered.
//
// WHAT IT DOES. CR 101.2: "can't" beats "can". For a sacrifice the token
// is folded into permanentCantBeSacrificedLocked, so every place that
// already honours "this permanent can't be sacrificed" honours it too: a
// "sacrifice a creature" choice leaves the token out (it is not a legal
// choice), a "sacrifice it" naming the token does nothing, a
// sacrifice-all sweep steps over it, and a pay-unless sacrifice offered
// while the trigger resolves cannot take it (the Tamiyo and Sigarda
// rulings: an option to sacrifice that the ability offers is one it
// can't make you take). For an exile the general route refuses the move
// before its replacement window opens (routeCardToZoneLocked), and a
// batch steps over the leg (routeLegNothingToDoLocked): the instruction
// does nothing to that token.
//
// WHAT IS NOT GATED, on purpose. A COST paid for an activated ability (a
// mana ability activated while the trigger resolves) or for a spell is
// that ability's or spell's, not the trigger's (CR 601.2h, 602.2): the
// cost bar (sacrificeCostBarredLocked) and a cost's sacrifice
// (sacrificeWithAnswerLocked with mustSettleNow) read only
// permanentCantBeSacrificedStaticLocked, and an exile route that names a
// cost cause is never barred.

// TriggerTokenProtection is one printed "triggered abilities you control
// can't cause you to sacrifice or exile creature tokens you control"
// static. Catalog data.
type TriggerTokenProtection struct {
	// Label is the clause as printed.
	Label string
}

// CatalogTriggerTokenProtections returns the protections a permanent
// with the given catalog key has. carddef.go sets it from CardDef.
var CatalogTriggerTokenProtections func(key string) []TriggerTokenProtection

// triggeredCauseOf is the controller of the triggered ability `cause`
// names, or uuid.Nil when it is not a triggered ability's effect.
func triggeredCauseOf(cause MoveCause) uuid.UUID {
	if cause.Kind != MoveCauseEffect || !cause.Triggered {
		return uuid.Nil
	}
	return cause.Controller
}

// triggerProtectsTokenLocked reports whether `c` is a creature token the
// triggered ability now being carried out can't make its controller
// sacrifice or exile: the trigger's controller controls `c` and a
// permanent with a TriggerTokenProtection. False for nil. Caller must
// hold g.mu (read or write). Reads only.
func (g *Game) triggerProtectsTokenLocked(c *Card) bool {
	return g.triggerProtectsTokenFromLocked(g.resolutionCauseLocked(), c)
}

// triggerProtectsTokenFromLocked is triggerProtectsTokenLocked with the
// cause named. Caller must hold g.mu (read or write). Reads only.
func (g *Game) triggerProtectsTokenFromLocked(cause MoveCause, c *Card) bool {
	if c == nil || !c.IsToken() || !c.IsCreature() {
		return false
	}
	who := triggeredCauseOf(cause)
	if who == uuid.Nil || who != c.Controller {
		return false
	}
	return g.controlsTriggerTokenProtectionLocked(who)
}

// controlsTriggerTokenProtectionLocked reports whether `player` controls
// a permanent with a printed TriggerTokenProtection. Caller must hold
// g.mu (read or write). Reads only.
func (g *Game) controlsTriggerTokenProtectionLocked(player uuid.UUID) bool {
	if CatalogTriggerTokenProtections == nil || g.Battlefield == nil {
		return false
	}
	for i := range g.Battlefield.Cards {
		src := &g.Battlefield.Cards[i]
		if src.Controller != player {
			continue
		}
		key := catalogAbilityKeyOf(src)
		if key == "" {
			continue
		}
		if len(CatalogTriggerTokenProtections(key)) > 0 {
			return true
		}
	}
	return false
}

// routeExileBarredLocked reports whether a route moving the battlefield
// permanent `id` into exile is a triggered ability's instruction that
// can't take it (#6099). A route that names a cost, a special action, a
// rule or a sandbox move is never barred; an unnamed cause is the
// resolving effect's, as routeCardToZoneLocked infers it. Caller must
// hold g.mu. Reads only.
func (g *Game) routeExileBarredLocked(r zoneRoute, id uuid.UUID) bool {
	if r.Dst != ZoneExile {
		return false
	}
	cause := r.Cause
	if cause.Kind == "" {
		cause = g.resolutionCauseLocked()
	}
	c := findBattlefieldCard(g, id)
	return g.triggerProtectsTokenFromLocked(cause, c) || g.barsControllersEffectLocked(cause, c)
}

// TriggerCantExileForEffect reports whether the triggered ability now
// resolving can't make its controller exile the battlefield permanent
// `cardID` (#6099). A card's "exile a creature you control" picker leaves
// it out, as sacrificeCandidatesLocked leaves out what can't be
// sacrificed: it is not a legal choice. False for a card that is not on
// the battlefield.
//
// Caller must hold g.mu (read or write).
func (g *Game) TriggerCantExileForEffect(cardID uuid.UUID) bool {
	c := findBattlefieldCard(g, cardID)
	return g.triggerProtectsTokenLocked(c) || g.barsResolvingEffectLocked(c)
}
