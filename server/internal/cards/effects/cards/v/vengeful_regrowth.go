package cardsv

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Vengeful Regrowth:
//
//	"Return up to three target land cards from your graveyard to the
//	 battlefield tapped. Create that many 4/2 green Plant Warrior creature
//	 tokens with reach.
//	 Flashback {6}{G}{G}"
//
// The targets still legal as it resolves return together (CR 608.2b); the tokens
// are counted from the lands that actually entered, so a land a
// replacement effect kept out makes no token. Flashback is the shared
// alternative cost.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "c4d05f64-d1bb-4725-81ba-baf737f3066c",
		Name:             "Vengeful Regrowth",
		Completeness:     effects.CompletenessFull,
		Purpose:          game.Purpose{EmptyWhen: game.EmptyWithoutTargets, Answers: game.AnswerValue},
		CastableZones:    []game.ZoneKind{game.ZoneGraveyard},
		AlternativeCosts: []game.AlternativeCost{effects.Flashback("{6}{G}{G}")},
		Targets:          effects.TargetCardInGraveyard("up to three target land cards from your graveyard", effects.YouOwn(), effects.Land()).WithCount(0, 3),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.ReturnFromGraveyardTogether{
				Targets:  effects.LegalTargetCardIDs(ctx),
				Tapped:   true,
				ThenTail: vengefulRegrowthTokens,
			}.Apply(ctx)
		},
	})
}

// vengefulRegrowthTokens is "create that many", one for each land that
// entered. An on-disk key.
var vengefulRegrowthTokens = effects.TogetherTail("vengeful-regrowth/tokens", func(ctx *effects.Context, entered []uuid.UUID, _ int) error {
	if len(entered) == 0 {
		return nil
	}
	return effects.CreateToken{Template: effects.TokenCard("4/2 green Plant Warrior with reach"), N: len(entered)}.Apply(ctx)
})
