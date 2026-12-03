package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Wary Zone Guard — Creature — Human Survivor {2}{G}, 3/3 (Alchemy: Duskmourn,
// S82 GAP7 f121, #6479):
//
//	"Wary Zone Guard enters tapped.
//	 Survival — At the beginning of your second main phase, if Wary Zone Guard
//	 is tapped, return up to one target land card from your graveyard to the
//	 battlefield. Wary Zone Guard perpetually gets +1/+1."
//
// The land is an "up to one" target (CR 601.2c) and the Guard grows even when
// none was chosen; a land that left the graveyard in response is not returned.
// The Guard's change is its card's own (S7-04).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "edba6b04-d53f-428d-9486-0b22f2f0251c",
		Name:         "Wary Zone Guard",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.SelfEntersTapped()},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.Survival("Wary Zone Guard — return up to one target land card from your graveyard to the battlefield; Wary Zone Guard perpetually gets +1/+1",
					func(g *game.Game, item *game.StackItem) error {
						ctx := effects.NewContext(g, item)
						if t, ok := effects.FirstLegalTarget(ctx); ok && t.Kind == game.TargetCard {
							if err := (effects.ReturnFromGraveyard{Target: t.ID, Dest: game.ZoneBattlefield}).Apply(ctx); err != nil {
								return err
							}
						}
						return effects.PerpetuallyModifyCard(ctx, item.SourceCardID, game.ModifyPTMod(1, 1))
					}),
				effects.TargetCardInGraveyard("up to one target land card in your graveyard", effects.Land(), effects.YouOwn()).WithCount(0, 1)),
		},
	})
}
