package cardsmi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mudhole — Instant {2}{R} (Secret Lair Drop):
//
//	"Target player exiles all land cards from their graveyard."
//
// Bojuka Bog's exile of a target player's graveyard, narrowed to the land cards in
// it. The target is read as the spell resolves (CR 608.2b: a player who has left makes
// it do nothing), the lands are named before the first moves so none is skipped, and
// each goes to exile.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ce5ca56a-fce8-4e19-807f-7b8638fe4bcf",
		Name:         "Mudhole",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Targets:      effects.TargetPlayer("target player"),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if len(item.Targets) == 0 || item.Targets[0].Kind != game.TargetPlayer {
				return nil
			}
			p := ctx.Game.PlayerByIDForEffect(item.Targets[0].ID)
			if p == nil {
				return nil
			}
			var ids []uuid.UUID
			for _, c := range p.Graveyard.Cards {
				if c.IsLand() {
					ids = append(ids, c.InstanceID)
				}
			}
			for _, id := range ids {
				if err := (effects.ExileTarget{Target: id}).Apply(ctx); err != nil {
					return err
				}
			}
			return nil
		},
	})
}
