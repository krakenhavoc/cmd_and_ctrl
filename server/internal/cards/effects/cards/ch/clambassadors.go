package cardsch

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Clambassadors — Creature — Clamfolk {3}{U}, 4/4 (Unglued, gap7 f047,
// #6479):
//
//	"Whenever this creature deals damage to a player, choose an artifact,
//	 creature, or land you control. That player gains control of that
//	 permanent."
//
// Combat or not (any damage), once for each damage event to a player. The
// controller chooses as the trigger resolves (CR 608.2c, not a target), among
// the artifacts, creatures and lands they control as they stand (this creature
// included); the damaged player, carried as data, then gains control of the
// one chosen for good (CR 611.2a). A controller with none of the three
// chooses nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0b1fc8da-5fff-40a1-924e-5875c7b948a1",
		Name:         "Clambassadors",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WithDamageBySelf(effects.On(game.EventDealDamage, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return ev.Source == source.InstanceID && ev.Amount > 0 && g.PlayerByIDForEffect(ev.Target) != nil
			}, "Clambassadors — choose an artifact, creature, or land you control; that player gains control of it",
				func(g *game.Game, item *game.StackItem) error {
					if item.Trigger == nil {
						return nil
					}
					return effects.ChoosePermanents{
						Question: "Clambassadors — choose an artifact, creature, or land you control to give to the damaged player",
						Candidates: func(g *game.Game, of uuid.UUID) ([]uuid.UUID, int, int) {
							return effects.PermanentsControlledByMatching(g, of, effects.Or(effects.Artifact(), effects.Creature(), effects.Land())), 1, 1
						},
						Keyed: clambassadorsChosen,
						Carry: []uuid.UUID{item.Trigger.Event.Target},
					}.Apply(effects.NewContext(g, item))
				})),
		},
	})
}

// clambassadorsChosen gives the chosen permanent to the damaged player. An
// on-disk key: never renamed, never reused.
var clambassadorsChosen = effects.RegisterPermanentsPick("prompt-run/clambassadors-chosen", effects.PermanentsDef{
	ThenRun: func(ctx *effects.Context, picked game.PromptedPicks, r game.RunDone) error {
		if len(r.Carry) == 0 {
			return nil
		}
		for _, id := range picked.Cards() {
			if err := (effects.GainControl{Target: id, Controller: r.Carry[0], Duration: game.IndefiniteDuration(),
				Label: "Clambassadors — the damaged player gains control of it"}).Apply(ctx.AsGroupMember()); err != nil {
				return err
			}
		}
		return nil
	},
})
