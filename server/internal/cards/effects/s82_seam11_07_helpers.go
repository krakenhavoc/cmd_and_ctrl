package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam11_07_helpers.go — helpers for S82 seam S11-07 (#6479).
// Append-only.

// WheneverYouAttackDoubleTargetCreaturesPower is "Whenever you attack,
// double target creature's power until end of turn" for the card `name`:
// once per declaration (OncePerBatch), the target any creature, chosen as
// the trigger goes on the stack; the doubling reads the power as it
// resolves (CR 701.10b) and does nothing if the target is gone. Mr. Orfeo,
// the Boulder; Rule with an Even Hand (from the command zone).
func WheneverYouAttackDoubleTargetCreaturesPower(name string) game.TriggeredAbility {
	return OncePerBatch(Targeting(
		On(game.EventAttack, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
			return AttackDeclaredByYou(ev, source.Controller)
		}, name+" — double target creature's power until end of turn",
			Do(Instruction(func(ctx *Context) error {
				id := FirstLegalBattlefieldTarget(ctx)
				if id == uuid.Nil {
					return nil
				}
				return DoublePowerUntilEOT(ctx, id, name+" — double power")
			}))),
		TargetCreature("target creature")))
}
