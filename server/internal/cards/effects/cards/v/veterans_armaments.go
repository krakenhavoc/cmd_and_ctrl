package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Veteran's Armaments — Kindred Artifact — Soldier Equipment {2} (Morningtide, S82 OLD, #5592):
//
//	"Equipped creature has "Whenever this creature attacks or blocks, it gets
//	 +1/+1 until end of turn for each attacking creature."
//	 Whenever a Soldier creature enters, you may attach this Equipment to it.
//	 Equip {2}"
//
// The granted trigger is the equipped creature's own (ADR 0093); the attacking
// creatures, any player's, are counted as it resolves (CR 608.2h). The attach
// trigger watches any Soldier entering, whoever controls it.
//
// No simplification.
const veteransArmamentsGrant = "veterans-armaments/pump-per-attacker"

func init() {
	const text = "Whenever this creature attacks or blocks, it gets +1/+1 until end of turn for each attacking creature."
	effects.Register(effects.Spec{
		OracleID:     "a671f8ca-1177-4511-9d51-ca4ff12a5104",
		Name:         "Veteran's Armaments",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: veteransArmamentsGrant,
			Triggered: []game.TriggeredAbility{
				effects.OnAny([]game.EventKind{game.EventAttack, game.EventBlock}, effects.ThisAttacksOrBlocks,
					"Veteran's Armaments — it gets +1/+1 until end of turn for each attacking creature",
					func(g *game.Game, item *game.StackItem) error {
						n := effects.AttackingCreatureCount(g, item.Controller)
						if n == 0 || !effects.OnBattlefield(g, item.SourceCardID) {
							return nil
						}
						return effects.BoostUntilEOT{Target: item.SourceCardID, Power: n, Toughness: n, Label: "Veteran's Armaments — +1/+1 for each attacking creature"}.Apply(effects.NewContext(g, item))
					}),
			},
			Text: text,
		}},
		Static:    []game.StaticAbility{effects.GrantAbilitiesToAttached(veteransArmamentsGrant)},
		Triggered: []game.TriggeredAbility{effects.AttachThisToAnEnteringSoldier("Veteran's Armaments")},
		Activated: []effects.ActivatedAbility{effects.EquipAbility("{2}")},
	})
}
