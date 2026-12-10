package cardsu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Unexpected Allies — Sorcery {1}{R} (Alchemy Horizons: Baldur's Gate; S82
// GAP7 batch f191, #6479):
//
//	"Target nontoken creature you control gets +2/+0 and gains double team
//	 until end of turn. It also gains first strike until end of turn if it has
//	 the same name as another creature you control or a creature card in your
//	 graveyard."
//
// One target, all three changes made as it resolves, by the same continuous
// effects as Liara of the Flaming Fist's. The name test is Liara's
// (SharesANameWithAnotherCreatureOrGraveyardCreature) on effective names.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b954c5b9-b24e-4999-905a-fcb390509a45",
		Name:         "Unexpected Allies",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target nontoken creature you control", effects.YouControl(), effects.Not(effects.IsTokenPredicate())),
		Purpose:      effects.ForTargets(effects.BenefitUntilEOT(0, 2, 0, game.KeywordDoubleTeam)),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			id := effects.FirstLegalBattlefieldTarget(ctx)
			if id == uuid.Nil {
				return nil
			}
			if err := (effects.BoostUntilEOT{Target: id, Power: 2, Label: "Unexpected Allies — +2/+0 until end of turn"}).Apply(ctx); err != nil {
				return err
			}
			keywords := []string{game.KeywordDoubleTeam}
			if c, ok := ctx.Game.LookupCardForEffect(id); ok && effects.SharesANameWithAnotherCreatureOrGraveyardCreature(ctx.Game, c) {
				keywords = append(keywords, "first strike")
			}
			return effects.GrantKeywordUntilEOT{Target: id, Keywords: keywords, Label: "Unexpected Allies — double team"}.Apply(ctx)
		},
	})
}
