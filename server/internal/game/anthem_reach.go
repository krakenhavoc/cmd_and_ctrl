package game

import "github.com/google/uuid"

// anthem_reach.go — #7214, ADR 0242: what a lord's anthem gives, and to
// which creatures, for the view.
//
// A lord's static ("other artifact creatures you control get +1/+1",
// Chief of the Foundry) declared nothing a seat could read: its row was a
// label. So a seat pricing removal priced the lord as its own body and
// each creature it pumps at its pumped size, and removal went at a
// Thopter instead of the Chief whose removal shrinks every Thopter.

// AnthemPump is StaticAbility.Anthem: the power and toughness one
// declared anthem adds to each creature it applies to.
type AnthemPump struct {
	Power     int
	Toughness int
}

// AnthemReach is one declared anthem of a battlefield permanent and the
// creatures on the battlefield it applies to now.
type AnthemReach struct {
	Power     int
	Toughness int
	Creatures []uuid.UUID
}

// AnthemsForEffect is the declared anthems of g.Battlefield.Cards[i]
// with the creatures each reaches now, or nil. A permanent that lost
// all its abilities (CR 613.1f) has none, and a designation-gated
// static is counted only while its gate holds (staticAbilitiesOf).
// Caller holds g's read lock with the layers current.
func (g *Game) AnthemsForEffect(i int) []AnthemReach {
	if g == nil || g.Battlefield == nil || i < 0 || i >= len(g.Battlefield.Cards) {
		return nil
	}
	src := &g.Battlefield.Cards[i]
	if src.lostAllAbilities() {
		return nil
	}
	var out []AnthemReach
	for _, s := range staticAbilitiesOf(src) {
		if s.Anthem == nil || s.AppliesTo == nil {
			continue
		}
		r := AnthemReach{Power: s.Anthem.Power, Toughness: s.Anthem.Toughness}
		for j := range g.Battlefield.Cards {
			t := &g.Battlefield.Cards[j]
			if t.IsCreature() && s.AppliesTo(t, g, src) {
				r.Creatures = append(r.Creatures, t.InstanceID)
			}
		}
		out = append(out, r)
	}
	return out
}
