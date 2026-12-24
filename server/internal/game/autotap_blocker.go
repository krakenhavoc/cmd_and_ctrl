package game

import "github.com/google/uuid"

// autotap_blocker.go is #7562's exception (owner decision, Ian,
// 2026-12-23; ADR 0136). On a generic pip, the auto-tapper sacrifices an
// Eldrazi Spawn or Scion before an any-colour Treasure or Gold, so the
// Treasure's colour is kept for the rest of the turn ("fewest colours
// first", #2278). It keeps the body, and cracks the Treasure instead,
// only when the controller needs a blocker more. That is read from the
// visible board alone:
//
//  1. the body is untapped, so it could block;
//  2. the controller has at most blockerFewOthers other untapped
//     creatures, so the body is one of their few potential blockers; and
//  3. the opponents' creatures threaten lethal or near-lethal before the
//     controller's next turn: their total power is within
//     blockerNearLethal of the controller's life, or one opponent's
//     commander's power is within blockerNearLethal of what is left of
//     the commander-damage limit against that commander.
//
// Every opponent's creature counts, tapped or summoning-sick ones too,
// because each opponent untaps and may attack before the controller's
// next turn; a creature with defender does not. Evasion, other blockers'
// sizes and tricks are not weighed: a player who wants the other order
// locks a source in the preview or pays by hand.

const (
	// blockerFewOthers is the most other untapped creatures the
	// controller may have for the body to count as needed.
	blockerFewOthers = 2
	// blockerNearLethal is the margin, in life or commander damage, that
	// counts as near-lethal.
	blockerNearLethal = 5
)

// blockerThreatLocked reports whether the opponents' creatures threaten
// lethal or near-lethal against controller before its next turn (part 3
// above).
func (g *Game) blockerThreatLocked(controller uuid.UUID) bool {
	p := g.playerByIDLocked(controller)
	if p == nil || g.Battlefield == nil {
		return false
	}
	total := 0
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller == controller || !c.IsCreature() || HasKeyword(c, "defender") {
			continue
		}
		if o := g.playerByIDLocked(c.Controller); o == nil || o.Eliminated {
			continue
		}
		pow := c.CurrentPower()
		if pow <= 0 {
			continue
		}
		total += pow
		if limit := g.Settings.CommanderDamage; c.IsCommander && limit > 0 &&
			pow+blockerNearLethal >= limit-p.CommanderDamage[c.InstanceID] {
			return true
		}
	}
	return total > 0 && total+blockerNearLethal >= p.Life
}

// blockerNeededLocked reports whether the creature body c, which a mana
// ability sacrifices, is one controller needs as a blocker (all three
// parts above). threat is blockerThreatLocked(controller), read once per
// plan.
func (g *Game) blockerNeededLocked(controller uuid.UUID, c *Card, threat bool) bool {
	if !threat || c == nil || c.Tapped || !c.IsCreature() {
		return false
	}
	others := 0
	for i := range g.Battlefield.Cards {
		o := &g.Battlefield.Cards[i]
		if o.InstanceID != c.InstanceID && o.Controller == controller && o.IsCreature() && !o.Tapped {
			others++
		}
	}
	return others <= blockerFewOthers
}

// slotsColourlessOnly reports whether every slot a source adds makes only
// {C} (an Eldrazi Spawn or Scion).
func slotsColourlessOnly(slots []ProducedManaEntry) bool {
	for _, sl := range slots {
		if !colourlessOnly(sl) {
			return false
		}
	}
	return len(slots) > 0
}
