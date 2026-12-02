package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Sword of Dungeons & Dragons — Artifact — Equipment {3} (The List, S82
// gap7 batch f021):
//
//	"Equipped creature gets +2/+2 and has protection from Rogues and from
//	 Clerics.
//	 Whenever equipped creature deals combat damage to a player, create a
//	 4/4 gold Dragon creature token with flying and roll a d20 (a
//	 twenty-sided die). If you roll a 20, repeat this process.
//	 Equip {2}"
//
// The d20 goes through the dice door, so a replaced roll asks its chooser
// and the repeat reads the kept result: the process (token, then roll) runs
// again for each natural 20. The printed token is colorless; "gold" is its
// frame colour.
//
// No simplification.
func init() {
	swordOfDungeonsAndDragonsRolled = effects.CardTail("dice/sword-of-dungeons-and-dragons", func(ctx *effects.Context, o game.TailOutcome) error {
		if len(o.Rolls) == 0 || o.Rolls[0] != 20 {
			return nil
		}
		return swordOfDungeonsAndDragonsProcess(ctx)
	})
	effects.Register(effects.Spec{
		OracleID:     "8e0b725c-b27a-4aa2-8e4b-6ab47e73927d",
		Name:         "Sword of Dungeons & Dragons",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.PumpAttached(2, 2),
			effects.GrantToAttached("protection from Rogues", "protection from Clerics"),
		},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventDealDamage, effects.Cmdr2S45EquippedCreatureDealtCombatDamageToAPlayer,
				"Sword of Dungeons & Dragons — create a 4/4 Dragon with flying and roll a d20; repeat on a 20",
				func(g *game.Game, item *game.StackItem) error {
					return swordOfDungeonsAndDragonsProcess(effects.NewContext(g, item))
				}),
		},
		Activated: []effects.ActivatedAbility{effects.EquipAbility("{2}")},
	})
}

// swordOfDungeonsAndDragonsRolled is set in init: the tail repeats the
// process, so it names itself.
var swordOfDungeonsAndDragonsRolled game.TailRef

func swordOfDungeonsAndDragonsProcess(ctx *effects.Context) error {
	if err := (effects.CreateToken{Template: effects.TokenCard("4/4 colorless Dragon with flying"), N: 1}).Apply(ctx); err != nil {
		return err
	}
	return effects.RollDice{Sides: 20, N: 1, Then: swordOfDungeonsAndDragonsRolled}.Apply(ctx)
}
