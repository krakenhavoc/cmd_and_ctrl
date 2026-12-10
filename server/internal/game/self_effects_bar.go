package game

import "github.com/google/uuid"

// self_effects_bar.go — "Spells and abilities you control can't destroy,
// exile, target, or cause you to sacrifice <this>" (A Good Thing, S82
// S9-20, #6479).
//
// The permanent carries the bar as layered data
// (Characteristic.BarsControllersEffects, set by its own layer-6 static),
// and the CAUSE is the one move_cause.go already infers: the stack item
// whose resolution is open (resolutionCauseLocked), or the cause a route
// names. The bar applies when that cause is an EFFECT and its controller
// is the permanent's controller. It is the trigger-token bar's sibling
// (trigger_token_protection.go) and is read at the same places:
//
//   - a sacrifice an effect asks for (permanentCantBeSacrificedLocked, and
//     an offered "unless you sacrifice"): the permanent is not a legal
//     choice and "sacrifice it" does nothing; a COST is never barred;
//   - an exile route (routeExileBarredLocked), and a choose-to-exile
//     picker (TriggerCantExileForEffect);
//   - a destruction (destroyBattlefieldPermanentLocked,
//     DestructibleForEffect): nothing happens, as for indestructible
//     (CR 702.12b);
//   - targeting is the static's SourceTargetingBar with ControllersOwn.
//
// A state-based action, a cost and a sandbox move are nobody's spell or
// ability, so none of them is barred.

// barsControllersEffectLocked reports whether `c` can't be destroyed,
// exiled or sacrificed by the effect `cause` names. False for nil.
//
// Caller must hold g.mu. Reads only.
func (g *Game) barsControllersEffectLocked(cause MoveCause, c *Card) bool {
	if c == nil || c.effective == nil || !c.effective.BarsControllersEffects {
		return false
	}
	return cause.Kind == MoveCauseEffect && cause.Controller != uuid.Nil && cause.Controller == c.Controller
}

// barsResolvingEffectLocked is barsControllersEffectLocked for the effect
// now resolving.
//
// Caller must hold g.mu. Reads only.
func (g *Game) barsResolvingEffectLocked(c *Card) bool {
	return g.barsControllersEffectLocked(g.resolutionCauseLocked(), c)
}
