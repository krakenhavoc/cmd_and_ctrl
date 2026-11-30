package game

import "github.com/google/uuid"

// damage_named_sources.go — "the amount of damage dealt to this creature this
// turn by other sources named Blazing Effigy" (S82 OLD b868, Legends).

// DamageDealtToPermanentThisTurnByOtherSourcesNamedForEffect is the damage
// dealt this turn to the permanent `victimID` (read as the object it is now or
// most recently was, PermanentRefForEffect, so a creature that has just died
// still answers, CR 608.2h) by sources other than the victim itself whose name
// was `name` as they dealt it. Damage after replacement and prevention, combat
// or not. A record that carries no name counts for nothing.
//
// Caller must hold g.mu.
func (g *Game) DamageDealtToPermanentThisTurnByOtherSourcesNamedForEffect(victimID uuid.UUID, name string) int {
	if len(g.TurnTally.DamagedObjects) == 0 || name == "" {
		return 0
	}
	victim, ok := g.PermanentRefForEffect(victimID)
	if !ok {
		return 0
	}
	total := 0
	for _, rec := range g.TurnTally.DamagedObjects {
		if rec.Victim == victim && rec.Source.ID != victim.ID && rec.SourceName == name {
			total += rec.Amount
		}
	}
	return total
}
