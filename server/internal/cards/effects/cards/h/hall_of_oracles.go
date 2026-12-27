package cardsh

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Hall of Oracles — Land (EDHREC rank 6679):
//
//	"{T}: Add {C}.
//	 {1}, {T}: Add one mana of any color.
//	 {T}: Put a +1/+1 counter on target creature. Activate only as a
//	 sorcery and only if you've cast an instant or sorcery spell this
//	 turn."
//
// A Strixhaven filter land with a Spellslinger rider. The filter is a
// mana ability with a mana cost, paid from mana already floating (the
// Signet posture). The counter ability prints both instructions:
// "only as a sorcery" is SorcerySpeed, and "only if you've cast an
// instant or sorcery spell this turn" is the condition (CR 602.1b,
// #743), read off your cast tally for this turn. A spell counts
// once cast, whether it resolved or not.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0bb896ba-e15e-43a9-9120-e674d7ba003c",
		Name:         "Hall of Oracles",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{
			{
				Cost:     effects.ManaAbilityCost{Tap: true},
				Produced: "{C}",
				Label:    "Add {C}",
			},
			{
				Cost:     effects.ManaAbilityCost{Tap: true, Mana: "{1}"},
				Produced: "{W|U|B|R|G}",
				Label:    "{1}, {T}: Add one mana of any color",
			},
		},
		Activated: []effects.ActivatedAbility{{
			Label:        "{T}: Put a +1/+1 counter on target creature. Activate only as a sorcery and only if you've cast an instant or sorcery spell this turn.",
			Cost:         effects.TapCost(),
			Targets:      effects.TargetCreature("target creature"),
			SorcerySpeed: true,
			Condition:    hallOfOraclesCastInstantOrSorceryThisTurn,
			Effect:       effects.B36CounterOnChosenAnimal,
		}},
	})
}

// hallOfOraclesCastInstantOrSorceryThisTurn is the Hall's counter
// condition: you cast an instant or sorcery this turn, each spell read as it
// became cast (CR 601.2i).
func hallOfOraclesCastInstantOrSorceryThisTurn(g *game.Game, controller, _ uuid.UUID) bool {
	return g.CastTallyFor(controller).InstantSorcery > 0
}
