package legal

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// you_prevent.go is #7313 (ADR 0009's amendment of 2026-12-23): a row or
// spell whose every prevention is of damage dealt to its controller
// (Purpose.PreventsOnlyDamageToYou: Thought Lash, Riot Control, a Circle
// of Protection) matches `prevent` only where a threat could deal damage
// to the player. It saves no creature or other permanent, so an
// opponent's item aimed only at a permanent, or a fight of blocked and
// blocking creatures, is nothing it answers.

// narrowPrevent narrows `prevent` in matched for a move whose preventions
// are all of combat damage (combatOnlyPrevent, #7251), all of damage to
// the seat (#7313), or both (Inkshield), which only a combat that could
// damage the seat matches. It never adds a match for the second, and
// every other kind is left as it is.
func (w *answerWindow) narrowPrevent(matched game.Answers, combatOnly, youOnly bool) game.Answers {
	matched = w.combatOnlyPrevent(matched, combatOnly)
	if youOnly && !w.youCombatPrevent && (combatOnly || !w.youPrevent) {
		matched &^= game.AnswerPrevent
	}
	return matched
}

// readYouThreat sets youPrevent when an opponent's item on the stack
// could damage the seat itself, and youCombatPrevent when an attack could.
// readStack runs first: a threat it holds back under a harmless item
// (#7173) is held back here too. Before blockers are declared the combat
// matches no `prevent` (beforeBlocksIdle, #7229), so an attack counts only
// after.
func (w *answerWindow) readYouThreat(g *game.Game, seat uuid.UUID) {
	for _, e := range w.threats {
		if e.controller != seat && !e.item.EndsOnlyExpiredGoads() && itemThreatensPlayer(g, seat, e) {
			w.youPrevent = true
			break
		}
	}
	if g.Battlefield == nil {
		return
	}
	switch g.Turn.Step {
	case game.StepDeclareBlockers, game.StepFirstStrikeDamage:
	default:
		return
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.AttackingTarget != uuid.Nil && attackReachesPlayer(g, seat, c) {
			w.youCombatPrevent = true
			return
		}
	}
}

// itemThreatensPlayer reports whether the opponent's item `e` could
// damage the seat: it targets the seat with something `prevent` answers
// (targetOnYouKinds, #7334), it targets something else and also damages a
// player it doesn't target (Smash to Smithereens), or it targets nothing
// and reaches the seat (a possible wipe, as readStack reads it).
func itemThreatensPlayer(g *game.Game, seat uuid.UUID, e stackEntry) bool {
	targeted := false
	if e.item != nil {
		for _, r := range e.item.Targets {
			switch r.Kind {
			case game.TargetPlayer:
				targeted = true
				if r.ID == seat && targetOnYouKinds(g, e).Has(game.AnswerPrevent) {
					return true
				}
			case game.TargetCard, game.TargetSelf:
				targeted = true
			}
		}
	}
	if targeted && damagesUntargetedPlayer(g, e) {
		return true
	}
	if !targeted && e.spell() && untargetedSpellReaches(g, seat, e) {
		return true
	}
	return e.item != nil && abilityReaches(g, seat, e.item)
}

// damagesUntargetedPlayer reports whether the item `e`, which has a
// target, declares that it also damages a player it doesn't target
// (Purpose.DamagesUntargetedPlayer): the card's own purpose or a chosen
// mode's for a spell, the catalog row's for an ability. An item whose
// purpose can't be read (an uncatalogued card, a reflexive trigger, a
// face-down source) says yes: a missed response costs the player more
// than an extra stop. A catalogued one that declares nothing says no.
func damagesUntargetedPlayer(g *game.Game, e stackEntry) bool {
	if !e.spell() {
		if src := cardAnywhere(g, e.item.SourceCardID); src != nil && src.FaceDown {
			return true
		}
		p, ok := e.item.AbilityPurpose(nil)
		return !ok || p.DamagesUntargetedPlayer
	}
	// A spliced text (CR 702.47a) is another card's, which this doesn't read.
	if e.card == nil || len(e.item.Spliced) > 0 {
		return true
	}
	key := game.CatalogKey(*e.card)
	if key == "" || game.IsCatalogCard == nil || !game.IsCatalogCard(key) {
		return true
	}
	if game.CardPurposeOfPtr(e.card).DamagesUntargetedPlayer {
		return true
	}
	modes := game.ModeSpecFor(key)
	if modes == nil {
		return false
	}
	for _, i := range e.item.Modes {
		if i >= 0 && i < len(modes.Options) && modes.Options[i].Purpose.DamagesUntargetedPlayer {
			return true
		}
	}
	return false
}

// attackReachesPlayer reports whether the attacker `c` could deal combat
// damage to the seat itself. It has to attack the seat, not a planeswalker
// or battle (CR 510.1b), or a planeswalker of the seat's with trample over
// planeswalkers (CR 702.19c). It also has to be unblocked, or to assign
// damage past its blockers: trample (CR 702.19b), or "as though it weren't
// blocked" (CR 510.1c).
func attackReachesPlayer(g *game.Game, seat uuid.UUID, c *game.Card) bool {
	over := game.HasKeyword(c, game.KeywordTrampleOverPlaneswalkers)
	if c.AttackingTarget != seat && !(over && g.DefendingPlayerForAttackForEffect(c.AttackingTarget) == seat) {
		return false
	}
	if over || g.UnblockedAttackerForEffect(c.InstanceID) || game.HasKeyword(c, "trample") {
		return true
	}
	eff := c.Effective()
	return eff.AssignsAsThoughUnblocked || eff.MustAssignAsThoughUnblocked
}
