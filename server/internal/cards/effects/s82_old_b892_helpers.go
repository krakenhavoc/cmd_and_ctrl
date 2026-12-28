package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b892_helpers.go — Arabian Nights, batch 892 (#5641): creatures with
// keywords, other creatures, lands, life gain and loss.

// OldB892SourceIsADesert reports whether the damage source `source` is a Desert
// (a land with that subtype, read through the layers while it is on the
// battlefield, as last known otherwise).
func OldB892SourceIsADesert(g *game.Game, source uuid.UUID) bool {
	c, ok := g.LookupCardForEffect(source)
	return ok && c.IsLand() && c.HasSubtype("Desert")
}

// OldB892PreventDamageFromDeserts is "Prevent all damage that would be dealt to
// this creature by Deserts" (Desert Nomads): a standing CR 615 prevention of
// damage from a Desert source, combat damage or not.
func OldB892PreventDamageFromDeserts(label string) game.ReplacementEffect {
	r := oldB875PreventAllDamageToThisFrom(label, func(g *game.Game, _ *game.Card, source uuid.UUID) bool {
		return OldB892SourceIsADesert(g, source)
	})
	r.Label = label
	return r
}

// OldB892PreventDamageFromDesertsToItAndItsBand is Camel's "As long as this
// creature is attacking, prevent all damage Deserts would deal to this creature
// and to creatures banded with this creature": a prevention that applies only
// while the Camel is an attacker, to damage from a Desert dealt to the Camel or
// to another creature of its band (CR 702.22).
func OldB892PreventDamageFromDesertsToItAndItsBand(label string) game.ReplacementEffect {
	return game.ReplacementEffect{
		Watches:         []game.EventKind{game.EventDealDamage},
		Prevention:      true,                     // CR 615.1a
		PreventionNames: game.PreventionNamesBoth, // CR 801.13b
		PreventsAll:     true,
		AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
			if src == nil || ev.Kind != game.RepEventDamage || ev.DamageAmount <= 0 || ev.Source == uuid.Nil || src.AttackingTarget == uuid.Nil {
				return false
			}
			if !OldB892SourceIsADesert(g, ev.Source) {
				return false
			}
			if ev.DamageTarget == src.InstanceID {
				return true
			}
			for _, mate := range g.BandMatesForEffect(src.InstanceID) {
				if mate == ev.DamageTarget {
					return true
				}
			}
			return false
		},
		Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
			ev.Cancel()
			return nil
		},
		Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID { return src.Controller },
		Label:      label,
	}
}

// OldB892PlayerWithMostLife is the one player whose life total is greater than
// each other player's, among the players still in the game (Ghazbán Ogre's "a
// player has more life than each other player"). False when two or more share
// the highest total.
func OldB892PlayerWithMostLife(g *game.Game) (uuid.UUID, bool) {
	best, tied := uuid.Nil, false
	bestLife := 0
	for _, p := range g.Seats {
		if p == nil || p.Eliminated {
			continue
		}
		switch {
		case best == uuid.Nil || p.Life > bestLife:
			best, bestLife, tied = p.ID, p.Life, false
		case p.Life == bestLife:
			tied = true
		}
	}
	return best, best != uuid.Nil && !tied
}
