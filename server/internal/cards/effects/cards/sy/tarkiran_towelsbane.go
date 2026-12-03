package cardssy

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Tarkiran Towelsbane — {5}{R}{W} Legendary Creature — Shark Rebel 2/2
// (Unknown Event, S82 gap7 f071, #6479):
//
//	"When Tarkiran enters, create five 1/1 red Human Rebel creature tokens.
//	 Whenever one or more Rebels you control deal combat damage to a player,
//	 you gain 2 life."
//
// Feline Sovereign's one-or-more combat damage trigger over the Rebel type,
// and a token row for the card's own 1/1 red Human Rebel.
//
// No simplification.
func init() {
	isRebel := func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return c.HasSubtypeWord("Rebel") }
	effects.Register(effects.Spec{
		OracleID:     "a02b97ea-7bb9-45af-84d1-bbe9a62bb253",
		Name:         "Tarkiran Towelsbane",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 5, CreatureTokens: 5},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Tarkiran Towelsbane — create five 1/1 red Human Rebel creature tokens",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("1/1 red Human Rebel"), N: 5})),
			effects.WheneverOneOrMoreCreaturesYouControlDealCombatDamageToAPlayer(isRebel,
				"Tarkiran Towelsbane — you gain 2 life", effects.Do(effects.GainLife{Amount: 2})),
		},
	})
}
