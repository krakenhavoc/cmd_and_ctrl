package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Inspiring Leader — Legendary Enchantment — Background {2}{W}
// (EDHREC rank 2838):
//
//	"Commander creatures you own have "Creature tokens you control
//	 get +2/+2.""
//
// The go-wide Background: a granted static (ADR 0093 Decision 10), so the
// commander creature is its source and "you" is whoever controls the
// commander. A commander an opponent has taken grows the thief's tokens;
// two commander creatures each have the ability, +4/+4 in all (its
// 2022-06-10 ruling); and a commander that has lost its abilities has lost
// this one. "Choose a Background" is a deck-construction rule (CR
// 702.124), the deck importer's business.
//
// No simplification.
const inspiringLeaderGrant = "inspiring-leader/creature-tokens"

func init() {
	effects.Register(effects.Spec{
		OracleID:     "d46dcc75-55ff-4226-a392-a49755d269d2",
		Name:         "Inspiring Leader",
		Completeness: effects.CompletenessFull,
		// #8402: what the grant gives a commander creature, for a bot.
		Purpose: game.Purpose{CommanderGrant: &game.CommanderGrant{Team: &game.StandingGrant{Pump: game.Pump{Power: 2, Toughness: 2}, TokensOnly: true}}},
		Grants: []effects.AbilityGrant{{
			Key: inspiringLeaderGrant,
			Static: []game.StaticAbility{effects.B16Anthem(func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return target.IsCreature() && effects.IsToken(*target) && target.Controller == source.Controller
			}, 2, 2)},
			Text: "Creature tokens you control get +2/+2.",
		}},
		Static: []game.StaticAbility{effects.GrantToCommanderCreaturesYouOwn(inspiringLeaderGrant)},
	})
}
