package cardsu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Undercity Plague — Sorcery {4}{B}{B}:
//
//	"Target player loses 1 life, discards a card, then sacrifices a
//	 permanent of their choice.
//	 Cipher (Then you may exile this spell card encoded on a creature you
//	 control. Whenever that creature deals combat damage to a player, its
//	 controller may cast a copy of the encoded card without paying its
//	 mana cost.)"
//
// In printed order (CR 608.2c): the life, then the discard the player
// chooses (CR 701.9a), then — once the card is in the graveyard — the
// sacrifice of a permanent they choose. Cipher is the engine's keyword
// (game/cipher.go, CR 702.99, #3867), asked after the sacrifice.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "aa997e63-be19-4b1a-8972-eebc8a720ded",
		Name:            "Undercity Plague",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{game.KeywordCipher},
		Targets:         effects.TargetPlayer("target player"),
		Purpose:         effects.ForTargets(game.TargetPurpose{Slot: 0, LifeLoss: 1, Discards: 1, Sacrifices: "permanent"}),
		OnResolve:       undercityPlagueResolve,
	})
}

func undercityPlagueResolve(_ *game.StackItem, ctx *effects.Context) error {
	var player uuid.UUID
	for _, t := range ctx.LegalTargets() {
		if t.Kind == game.TargetPlayer {
			player = t.ID
			break
		}
	}
	if player == uuid.Nil {
		return nil
	}
	if err := (effects.GainLife{Player: player, Amount: -1}).Apply(ctx); err != nil {
		return err
	}
	return ctx.Game.PlayerDiscardsThenKeyedForEffect(game.DiscardPrompt{
		Player: player,
		Source: ctx.Source(),
		N:      1,
	}, undercityPlagueDiscarded, nil)
}

// undercityPlagueDiscarded is "then sacrifices a permanent" once the discard
// has landed, keyed (#4253): the player who discarded is the one who
// sacrifices.
var undercityPlagueDiscarded = game.RegisterDiscardThen("choose-cards/undercity-plague-sacrifice", func(g *game.Game, r game.DiscardsDone) error {
	g.PlayerSacrificesNForEffect(r.Source, r.Player, effects.SacrificeSpec("a permanent"),
		"Undercity Plague — sacrifice a permanent", 1)
	return nil
})
