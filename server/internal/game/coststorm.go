package game

import "github.com/google/uuid"

// coststorm.go — coststorm (Friarball, Mystery Booster 2 playtest; S82
// #6479): "When you cast this spell, copy it for each different mana value
// among other spells and lands you've played this turn." Storm's shape
// (CR 702.40a) with a different count, read as the trigger resolves off
// the turn's record of what was played:
//
//   - each spell the player cast this turn other than this one, at the
//     mana value it had as it became cast (TurnTally.SpellManaValues; a
//     copy is not cast, CR 707.10, so it adds nothing);
//   - each land the player played this turn, whose mana value is 0
//     (CR 202.3a: a land has no mana cost; the back face of a modal
//     double-faced card played as a land has none either, CR 712.8f).

// CastManaValueRecord is one spell cast this turn: its caster, its
// instance ID and its mana value as it became cast.
type CastManaValueRecord struct {
	Player    uuid.UUID `json:"player"`
	Spell     uuid.UUID `json:"spell"`
	ManaValue int       `json:"manaValue"`
}

// CoststormCountForEffect is the number of different mana values among
// the spells `player` cast this turn other than `spell`, and the lands
// they played this turn.
//
// Caller must hold g.mu (read or write).
func (g *Game) CoststormCountForEffect(player, spell uuid.UUID) int {
	seen := map[int]bool{}
	for _, r := range g.TurnTally.SpellManaValues {
		if r.Player == player && r.Spell != spell {
			seen[r.ManaValue] = true
		}
	}
	if g.LandsPlayedThisTurnFor(player) > 0 {
		seen[0] = true
	}
	return len(seen)
}
