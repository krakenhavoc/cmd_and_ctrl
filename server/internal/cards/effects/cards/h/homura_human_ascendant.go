package cardsh

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Homura, Human Ascendant // Homura's Essence — {4}{R}{R} Legendary
// Creature — Human Monk 4/4 // Legendary Enchantment, a flip card
// (#1892, ADR 0151):
//
//	Top:     "Homura can't block.
//	          When Homura dies, return it to the battlefield flipped."
//	Flipped: "Creatures you control get +2/+2 and have flying and
//	          "{R}: This creature gets +1/+0 until end of turn.""
//
// The one card that says otherwise under CR 110.5b: the dies trigger
// returns the card from its graveyard flipped (ADR 0151 decision 6,
// game.ReturnFromGraveyardFlippedForEffect), under its owner's control
// (CR 400.3), as a new object (CR 400.7) that enters as Homura's
// Essence. If the card left the graveyard in response, nothing returns.
//
// The Essence is a red enchantment (CR 710.1c) that pumps and grants
// flying to every creature its controller controls, and grants each the
// firebreathing row as its own (ADR 0093): the creature's controller
// activates it and "this creature" is the creature.
//
// No simplification.
const (
	HomuraOracleID = "fa023c32-2cec-416c-90b7-07b7a19c82d4"
	HomuraGrant    = "homuras-essence/firebreathing"
)

func init() {
	effects.Register(effects.Spec{
		OracleID:     HomuraOracleID,
		Name:         "Homura, Human Ascendant",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.RestrictSelf(game.CantBlock)},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventLTB, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return effects.CardDied(ev, source)
			}, "Homura, Human Ascendant — return it to the battlefield flipped",
				func(g *game.Game, item *game.StackItem) error {
					return effects.ReturnFromGraveyard{
						Target:     item.SourceCardID,
						Dest:       game.ZoneBattlefield,
						Controller: uuid.Nil, // CR 400.3: its owner's control
						Flipped:    true,
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
	effects.Register(effects.Spec{
		OracleID:     HomuraOracleID + "#1",
		Name:         "Homura's Essence",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: HomuraGrant,
			Activated: []effects.ActivatedAbility{{
				Label:   "{R}: This creature gets +1/+0 until end of turn.",
				Purpose: game.Purpose{Answers: game.AnswerPump, Pump: &game.Pump{Power: 1}},
				Cost:    effects.ManaCost("{R}"),
				Effect:  effects.ThisCreatureUntilEOT("Homura's Essence — +1/+0", 1, 0),
			}},
			Text: "{R}: This creature gets +1/+0 until end of turn.",
		}},
		Static: []game.StaticAbility{
			effects.Labelled(effects.B16Anthem(effects.B16CreaturesYouControl, 2, 2), "Creatures you control get +2/+2."),
			effects.Labelled(effects.KeywordGrant(effects.B16CreaturesYouControl, "flying"), "Creatures you control have flying."),
			effects.Labelled(effects.GrantAbilities(effects.B16CreaturesYouControl, HomuraGrant), "Creatures you control have \"{R}: This creature gets +1/+0 until end of turn.\""),
		},
	})
}
