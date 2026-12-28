package cardss

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Sakashima the Impostor Avatar — Vanguard (MTGO Vanguard, hand +0, life +1):
//
//	"{2}: Choose a creature you control. It becomes a copy of target creature
//	 except for its name."
//
// An activated ability of a vanguard, activated from its owner's command zone
// (CR 902.7, ADR 0232). The target is any creature, picked as the ability
// goes on the stack (CR 602.2b); the creature that becomes the copy is chosen
// as it resolves, not targeted, from the creatures its owner controls (CR
// 608.2d), so hexproof does not stop it. The copy lasts indefinitely (CR
// 707.2, 611.2b), keeps its own name (CR 707.9b), and keeps its counters,
// damage, controller and status as a copy effect leaves them. A target gone by
// resolution makes no copy (CR 608.2b). No simplification.
func init() {
	sakashimaAvatarPicked = effects.RegisterPermanentsPick("prompt-run/sakashima-the-impostor-avatar-copy", effects.PermanentsDef{
		Then: func(ctx *effects.Context, picked game.PromptedPicks) error {
			chosen := picked.Cards()
			targets := ctx.LegalTargets()
			if len(chosen) == 0 || len(targets) == 0 {
				return nil
			}
			name := ""
			if c, ok := ctx.Game.LookupCardForEffect(chosen[0]); ok {
				name = c.Name
			}
			return effects.BecomeCopy{
				Targets:  []uuid.UUID{chosen[0]},
				Of:       targets[0].ID,
				Duration: effects.CopyIndefinite,
				Except:   func(v *game.PrintedValues) { v.SetName(name) },
				Label:    "Sakashima the Impostor Avatar — becomes a copy of the target creature, except for its name",
			}.Apply(ctx.AsGroupMember())
		},
	})
	effects.Register(effects.Spec{
		OracleID:     "513a27a0-1fcf-4c39-b2a9-587afd2e6cba",
		Name:         "Sakashima the Impostor Avatar",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}: Choose a creature you control. It becomes a copy of target creature except for its name.",
			Zones:   effects.VanguardZone,
			Cost:    effects.ManaCost("{2}"),
			Targets: effects.TargetCreature("target creature"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.ChoosePermanents{
					Question: "Sakashima the Impostor Avatar — choose a creature you control",
					Candidates: func(g *game.Game, of uuid.UUID) ([]uuid.UUID, int, int) {
						ids := effects.PermanentsControlledByMatching(g, of, effects.Creature())
						return ids, 1, 1
					},
					Keyed: sakashimaAvatarPicked,
				}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}

// sakashimaAvatarPicked is the pick's registered rest. An on-disk key.
var sakashimaAvatarPicked effects.PermanentsThen
