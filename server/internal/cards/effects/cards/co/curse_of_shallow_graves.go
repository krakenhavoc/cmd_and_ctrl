package cardsco

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Curse of Shallow Graves — Enchantment — Aura Curse {2}{B} (Commander 2013,
// S82 older sets):
//
//	"Enchant player
//	 Whenever a player attacks enchanted player with one or more creatures,
//	 that attacking player may create a tapped 2/2 black Zombie creature
//	 token."
//
// One trigger per declaration per attacking player, controlled by the
// Curse's controller (CR 603.3a, #7466). The attacking player is asked and
// controls the token. The Zombie enters tapped.
//
// No simplification.
var curseOfShallowGravesMake = effects.MayYes("confirm/curse-of-shallow-graves", func(ctx *effects.Context, a game.ConfirmAnswer) error {
	return effects.CreateTokenAdvanced{Spec: effects.Token(effects.TokenCard("2/2 black Zombie")).EntersTapped(), N: 1, Controller: a.Chooser}.Apply(ctx)
})

func init() {
	const label = "Curse of Shallow Graves — the attacking player may create a tapped 2/2 black Zombie"
	effects.Register(effects.Spec{
		OracleID:     "dc66dbed-f979-4ad1-b5f9-08538886167f",
		Name:         "Curse of Shallow Graves",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantPlayer(),
		Purpose:      game.Purpose{Tokens: 1, CreatureTokens: 1},
		Triggered: []game.TriggeredAbility{
			effects.OldB383WhenAPlayerAttacksEnchantedPlayer(label, func(ctx *effects.Context, player uuid.UUID) error {
				return effects.MayChoice{
					Question: "Curse of Shallow Graves — create a tapped 2/2 black Zombie creature token?",
					Player:   player,
					Then:     curseOfShallowGravesMake,
				}.Apply(ctx)
			}),
		},
	})
}
