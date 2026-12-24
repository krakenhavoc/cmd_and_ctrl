package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Massive Zatcatl — Legendary Creature — Elf Cat Wizard {5}{G}{G}, 6/6
// (Unknown Event, S82 gap7 batch f075, #6479):
//
//	"Whenever you cast a creature spell, draw a card.
//	 Tap three untapped creatures you control: Add {G}{G}{G}."
//
// The mana ability's cost is three untapped creatures (Baylen's tap cost):
// it is not the {T} symbol, so a creature that arrived this turn, The
// Massive Zatcatl included, may be tapped to pay it (CR 302.6).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7b85a1a9-b52b-4a97-a21c-d82475ac8127",
		Name:         "The Massive Zatcatl",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.On(game.EventCast, effects.YouCastACreatureSpell, "The Massive Zatcatl — draw a card", effects.Do(effects.DrawCards{N: 1})),
				// #6696: what each such cast gives.
				game.Purpose{Fires: game.FiresYouCast, CastSpells: game.CastSpellsCreature, Draws: 1}),
		},
		ManaAbilities: []effects.ManaAbility{{
			Cost: effects.ManaAbilityCost{TapOthers: &game.TapOthersCost{
				Count:  3,
				Filter: effects.TargetPermanent("three untapped creatures you control", effects.Creature()),
				Label:  "three untapped creatures you control",
			}},
			Produced: "{G}{G}{G}",
			Label:    "Add {G}{G}{G}",
		}},
	})
}
