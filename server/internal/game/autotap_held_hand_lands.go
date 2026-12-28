package game

// autotap_held_hand_lands.go — tap85: a land's channel ability in hand is
// held like an instant.
//
// heldCardsFor skips every land in hand: a land is a land drop, and
// landDropColors counts it as a source. But the Kamigawa channel lands
// (Boseiju's {1}{G}, Otawara's {3}{U}, Eiganjo's {2}{W}, Takenuma's
// {3}{B}, Sokenzan's {1}{R}{R}) are held for their instant-speed
// ability, and once the land drop is spent, or on another player's turn,
// that ability is all the card is. A {1}{U} spell with two Mountains and
// three Islands then tapped a Mountain for its {1} and stranded
// Sokenzan's {1}{R}{R}, where a player tapping by hand pays from the
// Islands.
//
// So while `controller` has no land to play now (landDropColors is
// empty), each such ability whose cost prints a pip only some sources pay
// is held, as tap24 holds a permanent's ability. With a land drop open
// the land is left to landDropColors, as before: the judge would
// otherwise count the land as the source of its own channel. Cycling and
// landcycling are left out: they replace the card, and a held spell is
// never traded for one.
//
// ORDERING ONLY, under ADR 0136's held-cards rules: one more thing the
// judge asks "could this still be paid?" about, every comparison still
// asks heldThrift.noDearerThan, and nothing is activated.

import (
	"strings"

	"github.com/google/uuid"
)

// heldHandLandAbilitiesFor is the abilities of the lands in
// `controller`'s hand that work from the hand, cost mana with a pip only
// some sources pay, and could be activated now, while they have no land
// drop to spend. A held entry names no card (so restricted mana is not
// planned for it) and its land as abilitySource, so paying for that very
// ability leaves it out (heldCardsForWish).
func heldHandLandAbilitiesFor(g *Game, controller uuid.UUID) []heldCard {
	p := g.playerByIDLocked(controller)
	if p == nil || p.Hand == nil || len(landDropColors(g, controller)) > 0 {
		return nil
	}
	var out []heldCard
	for i := range p.Hand.Cards {
		c := &p.Hand.Cards[i]
		if !c.IsLand() {
			continue
		}
		for idx, ab := range activatedAbilitiesOf(c) {
			if len(out) >= heldAbilityCap {
				return out
			}
			if ab.Cycling || ab.Cost.Mana == "" || ab.Cost.Tap || !AbilityFunctionsFromZone(ab, ZoneHand) {
				continue
			}
			if !abilityActivatableNowLocked(g, controller, c, ab) {
				continue
			}
			parsed, err := ParseCost(ab.Cost.Mana)
			if err != nil {
				continue
			}
			h := heldCard{cost: parsed.unfolded(), zone: ZoneHand, abilitySource: c.InstanceID, abilityIndex: idx,
				now: !ab.SorcerySpeed || g.inOwnMainPhaseLocked(controller)}
			h.cost.XSlots = 0
			if len(h.cost.Required) == 0 {
				continue
			}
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
