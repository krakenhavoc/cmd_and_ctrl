package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Dementia Sliver — Creature — Sliver {3}{U}{B}, 3/3 (Time Spiral, S82 OLD gap
// batch d094, #5596):
//
//	"All Slivers have "{T}: Choose a card name. Target opponent reveals a card
//	 at random from their hand. If that card has the chosen name, that player
//	 discards it. Activate only during your turn.""
//
// Quilled Sliver's tribal grant of an activated ability (ADR 0093) to every
// Sliver at the table, with Cursed Scroll's name choice (free text, asked as the
// ability resolves, CR 201.2) and Friendly Fire's random reveal from the target's
// hand. "Your turn" is the turn of the controller of the Sliver that has the
// ability. An empty hand reveals nothing.
//
// No simplification.
const dementiaSliverGrant = "dementia-sliver/name-reveal"

func init() {
	effects.Register(effects.Spec{
		OracleID:     "d09b57c5-255b-41a5-959b-90d0fdc9752c",
		Name:         "Dementia Sliver",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: dementiaSliverGrant,
			Activated: []effects.ActivatedAbility{{
				Label:     "{T}: Choose a card name. Target opponent reveals a card at random from their hand. If that card has the chosen name, that player discards it. Activate only during your turn.",
				Cost:      effects.TapCost(),
				Condition: effects.DuringYourTurn(),
				Targets:   effects.TargetPlayer("target opponent", effects.Opponent()),
				Effect:    effects.OldD094DementiaSliverName,
			}},
			Text: "{T}: Choose a card name. Target opponent reveals a card at random from their hand. If that card has the chosen name, that player discards it. Activate only during your turn.",
		}},
		Static: []game.StaticAbility{
			effects.TribalAbilityGrant(effects.TribeFilter{Tribes: []string{"Sliver"}}, dementiaSliverGrant),
		},
	})
}
