package game

// autotap_held_abilities.go — tap24: the activated abilities of the
// payer's own permanents count as held, beside the cards in hand.
//
// A player who taps by hand keeps the colours a manland's animation
// (Raging Ravine's {2}{R}{G}), a utility land's ability (Nephalia
// Drownyard's {1}{U}{B}, {T}) or a creature's pump ({B}{B}) still needs,
// when another land pays the same cost. heldCardsFor judged only the
// cards in hand and the command zone, so the auto-tapper picked between
// two equally good payments without looking at the board's abilities.
//
// ORDERING ONLY, under ADR 0136's held-cards rules: an ability is one
// more thing the held judge asks "could this still be paid?" about.
// Every comparison still asks heldThrift.noDearerThan, so no Treasure,
// life, card or extra tap is spent to keep an ability payable, and
// nothing is activated.

import (
	"strings"

	"github.com/google/uuid"
)

// heldAbilityCap bounds how many board abilities one judge weighs, so a
// board of many pump creatures does not multiply every solve.
const heldAbilityCap = 8

// heldAbilitiesFor is `controller`'s activated abilities on the
// battlefield that a payment could leave unpayable: a non-mana ability
// that works there, whose mana cost prints a pip only some sources pay
// (a colour, {C}, {S}), and that could be activated now as far as its
// {T} goes (the source untapped, and a creature past summoning
// sickness). Loyalty abilities are left out: they cost no mana. Two
// abilities with the same cost and the same tapped source are one.
func heldAbilitiesFor(g *Game, controller uuid.UUID) []heldCard {
	var out []heldCard
	seen := map[string]bool{}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller != controller {
			continue
		}
		for idx, ab := range activatedAbilitiesOf(c) {
			if len(out) >= heldAbilityCap {
				return out
			}
			if ab.Cost.Mana == "" || ab.Cost.Loyalty != nil || !AbilityFunctionsFromZone(ab, ZoneBattlefield) {
				continue
			}
			// tap63 (#8507): nor one that can't be activated now for want
			// of a legal target, or whose "Activate only if" condition is
			// unmet. Hall of Heliod's Generosity with no enchantment card
			// in the graveyard has no {W} to keep open.
			if !abilityActivatableNowLocked(g, controller, c, ab) {
				continue
			}
			var self uuid.UUID
			if ab.Cost.Tap {
				if c.Tapped || g.ActivationSummoningSickLocked(c, controller) {
					continue
				}
				self = c.InstanceID
			}
			parsed, err := ParseCost(ab.Cost.Mana)
			if err != nil {
				continue
			}
			h := heldCard{cost: parsed.unfolded(), tapSelf: self, now: !ab.SorcerySpeed || g.inOwnMainPhaseLocked(controller),
				abilitySource: c.InstanceID, abilityIndex: idx}
			h.cost.XSlots = 0
			if len(h.cost.Required) == 0 {
				continue
			}
			key := h.cost.String() + "|" + self.String()
			if seen[key] {
				continue
			}
			seen[key] = true
			for _, r := range h.cost.Required {
				for _, opt := range r.Options {
					if k := strings.Index("WUBRG", opt); len(opt) == 1 && k >= 0 {
						h.colors[k] = true
					}
				}
			}
			out = append(out, h)
		}
	}
	return out
}
