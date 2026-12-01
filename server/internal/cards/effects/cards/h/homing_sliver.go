package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const homingSliverGrant = "homing-sliver/slivercycling"

// Homing Sliver — Creature — Sliver {2}{R}, 2/2 (Secret Lair Drop):
//
//	"Each Sliver card in each player's hand has slivercycling {3}.
//	 Slivercycling {3} ({3}, Discard this card: Search your library for a Sliver
//	 card, reveal it, put it into your hand, then shuffle.)"
//
// Its own Slivercycling {3} is typecycling (CR 702.29e) from the hand, Step
// Through's Wizardcycling over Sliver cards. The first line is a grant of that
// ability to the Sliver cards in EVERY player's hand (ADR 0093, zone grants, as
// Satoru Umezawa's; the recipient predicate takes every owner's cards, each
// activated by its owner), for as long as Homing Sliver is on the battlefield with
// its abilities.
//
// No simplification.
func init() {
	cycling := func() effects.ActivatedAbility {
		return effects.Typecycling("Slivercycling", "{3}", "a Sliver card", effects.LrwB1CardOfType("Sliver"))
	}
	effects.Register(effects.Spec{
		OracleID:     "34b4d137-780b-446c-8cdd-fd1673180971",
		Name:         "Homing Sliver",
		Completeness: effects.CompletenessFull,
		Activated:    []effects.ActivatedAbility{cycling()},
		Grants: []effects.AbilityGrant{{
			Key:       homingSliverGrant,
			Zone:      game.ZoneHand,
			Activated: []effects.ActivatedAbility{cycling()},
			Text:      "Slivercycling {3}",
		}},
		Static: []game.StaticAbility{
			effects.Labelled(effects.GrantAbilitiesInZone(game.ZoneHand, func(card *game.Card, _ *game.Game, source *game.Card) bool {
				return source != nil && card.HasSubtypeWord("Sliver")
			}, homingSliverGrant), "Each Sliver card in each player's hand has slivercycling {3}."),
		},
	})
}
