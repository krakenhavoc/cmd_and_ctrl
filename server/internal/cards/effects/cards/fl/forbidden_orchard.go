package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Forbidden Orchard — Land (EDHREC rank 724):
//
//	"{T}: Add one mana of any color.
//	 Whenever you tap this land for mana, target opponent creates a
//	 1/1 colorless Spirit creature token."
//
// A five-colour land whose drawback is a political gift: every tap
// hands one opponent of your choice a 1/1. The mana ability is City of
// Brass's ("any color", so no commander-identity narrowing); the
// trigger watches EventManaAbilityResolved — which the engine emits
// for a manual activation and for the auto-tapper alike — rather than
// the tap event, because "tap this land FOR MANA" is narrower than
// "becomes tapped" (City of Brass watches the wider one, as printed).
// The trigger targets, so the controller picks the opponent when it
// fires; with no opponent it is removed (CR 603.3d).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "cfd60d1f-9832-4408-b84e-0fd3018b015b",
		Name:         "Forbidden Orchard",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{W|U|B|R|G}",
			Label:    "Add one mana of any color",
			// #8432: the Spirit trigger below acts on an opponent, so the
			// auto-tapper reaches for the Orchard after the quieter sources.
			TriggerActsOnOpponent: true,
		}},
		Triggered: []game.TriggeredAbility{{
			Watches: []game.EventKind{game.EventManaAbilityResolved},
			AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				// "You": another player can tap this land for mana (Piracy).
				if ev.Source != source.InstanceID || ev.Actor != source.Controller {
					return false
				}
				_, ok := g.PermanentTappedForManaForEffect(ev)
				return ok
			},
			Targets: effects.TargetPlayer("target opponent", effects.Opponent()),
			Purpose: effects.ForTargets(game.TargetPurpose{Slot: 0, Tokens: 1}),
			Key:     "Forbidden Orchard — target opponent creates a 1/1 Spirit",
			Effect: func(g *game.Game, item *game.StackItem) error {
				if len(item.Targets) == 0 || item.Targets[0].Kind != game.TargetPlayer {
					return nil
				}
				return effects.CreateToken{
					Controller: item.Targets[0].ID,
					Template:   effects.TokenCard("1/1 colorless Spirit"),
					N:          1,
				}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}
