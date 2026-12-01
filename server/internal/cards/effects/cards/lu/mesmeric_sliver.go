package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

const mesmericSliverGrant = "mesmeric-sliver/fateseal"

// Mesmeric Sliver — Creature — Sliver {3}{U}, 2/2 (Secret Lair Drop):
//
//	"All Slivers have "When this permanent enters, you may fateseal 1." (To fateseal
//	 1, its controller looks at the top card of an opponent's library, then they may
//	 put that card on the bottom of that library.)"
//
// Constricting Sliver's grant of an optional enters trigger to every Sliver (this
// one included, as it enters). Fateseal 1 is Draugr Thought-Thief's look at another
// player's library (CR 701.29): the Sliver's controller chooses an opponent (asked
// only when there is more than one), looks at the top card of that library and may
// put it on the bottom. The choice of opponent, and the look, are made as the trigger
// resolves.
//
// No simplification.
func init() {
	const label = "Mesmeric Sliver — you may fateseal 1"
	t := effects.WhenThisEnters(label, effects.OldC002Fateseal1)
	t.OptionalPrompt = &game.TriggerOptionalPrompt{Question: "Fateseal 1?"}
	effects.Register(effects.Spec{
		OracleID:     "21c82044-6e16-4e41-a6d0-e4d7cb42f37c",
		Name:         "Mesmeric Sliver",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key:       mesmericSliverGrant,
			Triggered: []game.TriggeredAbility{t},
			Text:      "When this permanent enters, you may fateseal 1.",
		}},
		Static: []game.StaticAbility{
			effects.TribalAbilityGrant(effects.TribeFilter{Tribes: []string{"Sliver"}}, mesmericSliverGrant),
		},
	})
}
