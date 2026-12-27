package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Jedit Ojanen of Efrava — Legendary Creature — Cat Warrior {3}{G}{G}{G}, 5/5
// (Commander 2017, S82 gap batch c009, #5533):
//
//	"Forestwalk
//	 Whenever Jedit Ojanen attacks or blocks, create a 2/2 green Cat Warrior
//	 creature token with forestwalk."
//
// One trigger for the attack declaration or the first of its blocks (CR
// 509.3a, ThisAttacksOrBlocks); the token is Jedit Ojanen, Mercenary's.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "c065a7c0-272b-4b7e-a41c-7164352cd189",
		Name:            "Jedit Ojanen of Efrava",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"forestwalk"},
		Triggered: []game.TriggeredAbility{
			// #8698: the attack half, declared so the bot prices its own attack.
			effects.TriggerWithPurpose(effects.OnAny([]game.EventKind{game.EventAttack, game.EventBlock}, effects.ThisAttacksOrBlocks,
				"Jedit Ojanen of Efrava — create a 2/2 green Cat Warrior creature token with forestwalk",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("2/2 green Cat Warrior with forestwalk"), N: 1})),
				game.Purpose{Fires: game.FiresSelfAttacks, Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 2, CreatureTokenToughness: 2, CreatureTokenKeywords: "forestwalk"}),
		},
	})
}
