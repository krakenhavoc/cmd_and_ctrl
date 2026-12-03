package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Squadron Carrier — Artifact — Spacecraft {2}{W}, 4/4 at station 10 (Year of
// Edge of Eternities, Arena Alchemy; #6479):
//
//	"Spacecraft you control have "Exhaust — {W}: Conjure a card named Starfighter
//	 Pilot onto the battlefield."
//	 Station (Tap another untapped creature you control: Put charge counters equal
//	 to its power on this permanent. Activate only as a sorcery.)
//	 STATION 10+
//	 Creatures you control have flying."
//
// The grant is a catalog ability bundle given by a static to every Spacecraft
// its controller controls, this one included (an exhaust ability is once per
// game each). Station and the 10+ block are the shared station seam: the
// Carrier is a 4/4 artifact creature at ten charge counters, and while it is,
// creatures you control have flying.
//
// No simplification.
const squadronCarrierGrant = "squadron-carrier/exhaust-conjure-starfighter-pilot"

func init() {
	effects.Register(effects.Spec{
		OracleID:     "1fa82502-4933-45d2-83b9-93764ded0aae",
		Name:         "Squadron Carrier",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: squadronCarrierGrant,
			Activated: []effects.ActivatedAbility{{
				Label:   "Exhaust — {W}: Conjure a card named Starfighter Pilot onto the battlefield.",
				Purpose: game.Purpose{Answers: game.AnswerValue},
				Exhaust: true,
				Cost:    effects.ManaCost("{W}"),
				Effect:  effects.Do(effects.CheckConjure("Squadron Carrier", effects.Conjure{Names: []string{"Starfighter Pilot"}, Zone: game.ZoneBattlefield})),
			}},
			Text: "Exhaust — {W}: Conjure a card named Starfighter Pilot onto the battlefield.",
		}},
		Activated: []effects.ActivatedAbility{effects.Station()},
		Static: append(append(effects.SpacecraftAt(10, 4, 4),
			effects.GrantAbilities(func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return source != nil && target.Controller == source.Controller && target.HasSubtype(source.TextSubtype("Spacecraft"))
			}, squadronCarrierGrant)),
			game.StaticAbility{
				Layer:      game.Layer6Ability,
				ActiveWhen: effects.AtChargeCounters(10),
				AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
					return source != nil && target.Controller == source.Controller && target.IsCreature()
				},
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
					effects.AppendKeywordsTo(c, []string{"flying"})
				},
				Keywords: []string{"flying"},
			}),
	})
}
