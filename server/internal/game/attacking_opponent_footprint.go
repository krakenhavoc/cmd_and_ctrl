package game

import "github.com/google/uuid"

// attacking_opponent_footprint.go — a step done by the attacking
// opponent of an attack trigger (#8498, ADR 0018's amendment for #8498).
//
// A Curse's "Whenever enchanted player is attacked, you <do X>. Each
// opponent attacking that player does the same." is one ability of the
// Curse's controller (effects.CurseYouAndEachAttackingOpponent). Its
// second half is done by the attacking player, the triggering attack's
// Actor, and only when that player is an opponent of the item's
// controller: a Curse's controller attacking the enchanted player is no
// opponent attacking. The player is fixed by the triggering event before
// the batch exists, as FootprintCasterDraws's drawer is, so the check
// reads the step as the same step done by that one player.
//
// The token half needs no kind of its own: it is a FootprintCreateToken
// with TokenForAttacker, which declares the attacking player's token
// even when that player is the controller and the half does nothing.
// Declaring a token that is not made only adds a conflict.

const (
	// FootprintAttackingOpponentDraws: the attacking player of the
	// triggering EventAttack draws N cards, if that player is an
	// opponent of the item's controller (Curse of Verbosity's "the
	// attacking opponent does the same", #8498). Nothing when the
	// controller is the attacker. Refused with no attack event, or with
	// the attacker out of the game.
	FootprintAttackingOpponentDraws FootprintKind = "attacking_opponent_draws"
	// FootprintAttackingOpponentGainsLife: that player gains N life, on
	// the same terms (Curse of Vitality, #8498).
	FootprintAttackingOpponentGainsLife FootprintKind = "attacking_opponent_gains_life"
)

// addAttackingOpponentStepLocked declares a FootprintAttackingOpponent*
// step: FootprintDraw's or FootprintGainLife's access, for the attacking
// opponent instead of the item's controller.
func (g *Game) addAttackingOpponentStepLocked(a *triggerAccess, t *StackItem, s FootprintStep) bool {
	if s.N <= 0 || t.Trigger == nil || t.Trigger.Event.Kind != EventAttack {
		return false
	}
	p := g.playerByIDLocked(t.Trigger.Event.Actor)
	if p == nil || p.Eliminated {
		return false
	}
	if p.ID == t.Controller {
		// The controller attacked: the half does nothing.
		return true
	}
	switch s.Kind {
	case FootprintAttackingOpponentDraws:
		a.cards[p.ID] = true
		a.draws[p.ID] += s.N
		a.emit(EventDrawCard)
	case FootprintAttackingOpponentGainsLife:
		a.life[p.ID] |= lifeUp
		if a.gains == nil {
			a.gains = map[uuid.UUID][]int{}
		}
		a.gains[p.ID] = append(a.gains[p.ID], s.N)
		a.emit(EventChangeLife)
	default:
		return false
	}
	return true
}
