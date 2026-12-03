package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Delve too Deep — Sorcery {X}{B} (Unknown Event, S82 gap7 f055, #6479):
//
//	"Delve (Each card you exile from your graveyard while casting this spell
//	 pays for {1}.)
//	 Target creature gets -X/-X until end of turn. If X was 7 or greater,
//	 create a 7/7 black and red Demon creature token."
//
// Delve (CR 702.66) pays for the generic {X}; X is the announced X, so it is
// not lowered by the cards exiled. The token comes only if the spell resolves
// (a target that has become illegal fizzles it, CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3ace4689-c822-4434-bb6f-64e56b167a44",
		Name:         "Delve too Deep",
		Completeness: effects.CompletenessFull,
		XMatters:     true,
		Delve:        true,
		Targets:      effects.TargetCreature("target creature"),
		Purpose:      game.Purpose{Answers: game.AnswerRemove, Targets: game.ForTargets(game.TargetPurpose{Slot: 0, UntilEndOfTurn: game.TargetHarm})},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			id, ok := effects.B16FirstLegalTargetCard(ctx)
			if !ok {
				return nil
			}
			x := ctx.X()
			if err := (effects.BoostUntilEOT{Target: id, Power: -x, Toughness: -x, Label: "Delve too Deep — -X/-X until end of turn"}).Apply(ctx); err != nil {
				return err
			}
			if x >= 7 {
				return effects.CreateToken{Template: effects.TokenCard("7/7 black and red Demon"), N: 1}.Apply(ctx)
			}
			return nil
		},
	})
}
