package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Monster Mash-Up — Sorcery {3}{B}{B} (Unknown Event, S8-18, #6479):
//
//	"Put two target creature cards from graveyards onto the battlefield
//	 combined into one creature under your control. (The creature has the
//	 combined power and toughness of its cards. It has their names, types,
//	 text boxes, etc. They separate again if the creature leaves the
//	 battlefield.)"
//
// The combined creature is game/combined.go's: one object carrying both
// cards, with their total power and toughness, both names, every type,
// both mana costs and both text boxes, entering as one creature, and
// separating into its two cards wherever it goes when it leaves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "817f08a9-dbbf-4c68-9acb-1e6a8ba56b1e",
		Name:         "Monster Mash-Up",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetTwoCreatureCardsFromGraveyards(),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.CombineTwoTargetCreatureCards(ctx.Game, item)
		},
	})
}
