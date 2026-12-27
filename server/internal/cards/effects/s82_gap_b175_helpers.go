package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// TargetsACreatureOrPlaneswalkerYouControl passes when one of the spell's
// announced targets is a creature or planeswalker the modifier source's
// controller controls — Kasmina, Enigmatic Mentor's "Spells your
// opponents cast that target a creature or planeswalker you control cost
// {2} more to cast". A creature spell on the stack or a creature card in a
// graveyard is neither (TargetedPermanentYouControl). Pair it with
// OpponentsSpell and set ReadsTargets.
func TargetsACreatureOrPlaneswalkerYouControl() CostPredicate {
	return func(q game.CostQuery) bool {
		for _, t := range q.Targets {
			if c, ok := TargetedPermanentYouControl(q, t); ok && (c.IsCreature() || c.IsPlaneswalker()) {
				return true
			}
		}
		return false
	}
}

// YouHaveAtLeastLifeAboveStarting reports whether `player` has at least n
// life more than the player's own starting life total (ADR 0075) — Ajani,
// Strength of the Pride's 0. Read as the ability resolves.
func YouHaveAtLeastLifeAboveStarting(g *game.Game, player uuid.UUID, n int) bool {
	p := g.PlayerByIDForEffect(player)
	return p != nil && p.Life >= StartingLifeOfPlayer(g, p)+n
}
