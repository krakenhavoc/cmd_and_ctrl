package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// The Reaver Cleaver — Legendary Artifact — Equipment {2}{R}:
//
//	"Equipped creature gets +1/+1 and has trample and 'Whenever this
//	 creature deals combat damage to a player or planeswalker, create
//	 that many Treasure tokens.'
//	 Equip {3}"
//
// The trigger is the equipped creature's own (ADR 0093), so its
// controller makes the Treasures (CR 113.8), which is somebody else's
// when the Equipment sits on a creature its controller doesn't control,
// and it goes when the creature loses its abilities.
//
// The Treasure count reads ctx.Trigger().Event.Amount at RESOLUTION —
// the damage amount, as the trigger-context doc comment names it —
// rather than a value captured in Build, so a replacement that changed
// the damage in flight (Torbran, a prevention shield) is reflected in
// however many Treasures actually land.
//
// No simplification.
const theReaverCleaverGrant = "the-reaver-cleaver/treasures"

func init() {
	const label = "The Reaver Cleaver — create that many Treasure tokens"
	effects.Register(effects.Spec{
		OracleID:     "37a2a31d-51e6-4c07-b4c2-b206ad40eb42",
		Name:         "The Reaver Cleaver",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: theReaverCleaverGrant,
			Triggered: []game.TriggeredAbility{
				effects.OnCombatDamage(effects.ThisDealtCombatDamageToAPlayerOrPlaneswalker, label, theReaverCleaverCreateTreasures),
			},
			Text: "Whenever this creature deals combat damage to a player or planeswalker, create that many Treasure tokens.",
		}},
		Static: []game.StaticAbility{
			effects.PumpAttached(1, 1),
			effects.GrantToAttached("trample"),
			effects.GrantAbilitiesToAttached(theReaverCleaverGrant),
		},
		Triggered: []game.TriggeredAbility{
			// Retired: the trigger was the Equipment's own. A saved game may
			// hold one on the stack, which names this row by key and index
			// (ADR 0041 P9), so the row stays and never triggers.
			effects.NotHostTrigger(effects.OnCombatDamage(func(game.Event, *game.Card, game.Characteristic, *game.Game) bool { return false },
				label, theReaverCleaverCreateTreasures)),
		},
		Activated: []effects.ActivatedAbility{
			effects.EquipAbility("{3}"),
		},
	})
}

func theReaverCleaverCreateTreasures(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	n := ctx.Trigger().Event.Amount
	if n <= 0 {
		return nil
	}
	return effects.CreateToken{Controller: item.Controller, Template: effects.TreasureToken(), N: n}.Apply(ctx)
}
