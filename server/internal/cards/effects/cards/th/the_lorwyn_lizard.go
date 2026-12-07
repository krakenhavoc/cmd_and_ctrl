package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Lorwyn Lizard — Legendary Creature — Kithkin Lizard Druid {2}{G}, 2/2
// (Unknown Event, S82 gap8 g003, #6479):
//
//	"Whenever you cast a creature spell with a Lorwyn creature type you don't
//	 already control, draw a card. (The Lorwyn creature types are Elemental, Elf,
//	 Faerie, Giant, Goblin, Kithkin, Merfolk, and Treefolk.)
//	 {T}: Add X mana of any one color, where X is the number of different Lorwyn
//	 creature types among creatures you control without changeling. If you
//	 control all eight, add an additional {W}{W}{U}{U}{B}{B}{R}{R}{G}{G}."
//
// "A type you don't already control" is read as the spell has a Lorwyn type
// that no creature you control has now (a changeling you control has them all,
// CR 702.73a, so it makes every type "controlled"; a changeling spell has every
// type). The trigger fires as the spell is cast, before it is on the battlefield.
// The mana counts only creatures that are not changelings (the Lizard counts as
// a Kithkin); "all eight" is the eight types all being among those creatures,
// i.e. X is 8, and then the fixed ten mana is added on top of the X of one
// colour. The count is read as the mana ability resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "89e00b4b-2e26-4cc2-bc8a-e62b6703d55e",
		Name:         "The Lorwyn Lizard",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 1},
		ManaAbilities: []effects.ManaAbility{{
			Cost: effects.ManaAbilityCost{Tap: true},
			ProducedFunc: func(g *game.Game, controller, _ uuid.UUID) string {
				x := lorwynTypesWithoutChangeling(g, controller)
				out := effects.OneColorOfAmount(x)
				if x == len(lorwynCreatureTypes) {
					out += "{W}{W}{U}{U}{B}{B}{R}{R}{G}{G}"
				}
				return out
			},
			Label: "Add X mana of any one color, where X is the number of different Lorwyn creature types among creatures you control without changeling. If you control all eight, add an additional {W}{W}{U}{U}{B}{B}{R}{R}{G}{G}.",
		}},
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouCast(func(g *game.Game, controller uuid.UUID, c game.Card) bool {
				if !c.IsCreature() {
					return false
				}
				for _, t := range lorwynCreatureTypes {
					if !c.HasSubtype(t) {
						continue
					}
					if !controlsCreatureOfType(g, controller, t) {
						return true
					}
				}
				return false
			}, "The Lorwyn Lizard — draw a card", effects.Do(effects.DrawCards{N: 1})),
		},
	})
}

// lorwynCreatureTypes are the eight types the card's reminder text lists.
var lorwynCreatureTypes = []string{"Elemental", "Elf", "Faerie", "Giant", "Goblin", "Kithkin", "Merfolk", "Treefolk"}

// controlsCreatureOfType reports whether `player` controls a creature that is
// of `subtype` now (a changeling is every type).
func controlsCreatureOfType(g *game.Game, player uuid.UUID, subtype string) bool {
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == player && c.IsCreature() && c.HasSubtype(subtype) {
			return true
		}
	}
	return false
}

// lorwynTypesWithoutChangeling counts the different Lorwyn creature types
// among the creatures `player` controls that are not changelings.
func lorwynTypesWithoutChangeling(g *game.Game, player uuid.UUID) int {
	seen := map[string]bool{}
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller != player || !c.IsCreature() || c.Effective().AllCreatureTypes {
			continue
		}
		for _, t := range lorwynCreatureTypes {
			if c.HasSubtype(t) {
				seen[t] = true
			}
		}
	}
	return len(seen)
}
