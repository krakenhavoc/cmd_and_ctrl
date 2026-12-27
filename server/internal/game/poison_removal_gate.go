package game

import "github.com/google/uuid"

// poison_removal_gate.go — Quest Compleated Beast (S9-21, #6479):
//
//	"Your opponent can't gain life or remove poison counters."
//
// The life half is the existing CantGainLifeOpponents static. This is the
// other half: while a permanent with CardDef.OpponentsCantRemovePoisonCounters
// is on the battlefield with its abilities, no poison counter is removed from
// an opponent of its controller (CR 101.2: "can't" beats an effect that
// says to). The two places that take poison counters off a player read it:
// the counter window's settled exit (a negative delta, applyPlayerCounterLocked)
// and a loss emblem's "you lose all poison counters" (loss_emblem_reset.go).
// The sandbox verbs (SetPoison, AddPlayerCounter) are table corrections, not
// effects, and stay unrestricted.

// poisonRemovalBarredLocked reports whether some permanent bars removing
// poison counters from `player`. Caller must hold g.mu.
func (g *Game) poisonRemovalBarredLocked(player uuid.UUID) bool {
	if player == uuid.Nil || g.Battlefield == nil || CatalogLookup == nil {
		return false
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller == uuid.Nil || !g.IsOpponent(c.Controller, player) {
			continue
		}
		if d := catalogDef(catalogAbilityKeyOf(c)); d != nil && d.OpponentsCantRemovePoisonCounters {
			return true
		}
	}
	return false
}
