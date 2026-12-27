package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b218_helpers.go — S82 OLD batch 218 (Rivals of Ixalan, #5531).

// RaidPay is "Raid — If you attacked this turn, you may pay <cost> rather than
// pay this spell's mana cost" (Admiral's Order): an alternative cost offered
// only to a player who has declared an attack this turn, checked at announce
// and in the view like every conditional offer (CR 118.9).
func RaidPay(cost string) game.AlternativeCost {
	return game.AlternativeCost{
		Key:      "raid",
		Label:    "Raid — pay " + cost + " rather than this spell's mana cost",
		ManaCost: cost,
		Condition: func(g *game.Game, controller uuid.UUID) bool {
			return B18AttackedThisTurn(g, controller)
		},
	}
}

// RaidCostsLess is "Raid — This spell costs {n} less to cast if you attacked
// this turn" (Siren Reaver), read as the cost is determined (CR 601.2f).
func RaidCostsLess(n int, label string) game.CostModifier {
	return CostsLess(n, label, func(q game.CostQuery) bool {
		return q.Game != nil && B18AttackedThisTurn(q.Game, q.Controller)
	})
}

// OldB218AttackerHasPathOfMettleKeyword is the attacker Path of Mettle
// counts: one you declared that has first strike, double strike, vigilance
// and/or haste, read through the layers.
func OldB218AttackerHasPathOfMettleKeyword(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if !AttackDeclaredByYou(ev, source.Controller) {
		return false
	}
	g.RecomputeLayersIfStaleLocked()
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && OldB218HasFirstStrikeDoubleStrikeVigilanceOrHaste(c)
}

// OldB218HasFirstStrikeDoubleStrikeVigilanceOrHaste is "has first strike,
// double strike, vigilance, or haste" on a card read through the layers.
func OldB218HasFirstStrikeDoubleStrikeVigilanceOrHaste(c game.Card) bool {
	for _, kw := range []string{"first strike", "double strike", "vigilance", "haste"} {
		if game.HasKeyword(&c, kw) {
			return true
		}
	}
	return false
}

// OldB218DistinctManaValues counts the different mana values among the cards
// exiled with `source` (the object, CR 607.2a): Azor's Gateway's "cards with
// five or more different mana values".
func OldB218DistinctManaValues(g *game.Game, source game.PermissionCardRef) int {
	seen := map[int]bool{}
	for _, c := range g.ExiledWithForEffect(source) {
		seen[c.ManaValue()] = true
	}
	return len(seen)
}
