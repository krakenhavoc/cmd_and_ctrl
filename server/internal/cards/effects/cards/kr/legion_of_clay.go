package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Legion of Clay — Enchantment {3}{G} (Alchemy: The Brothers' War, S82 GAP7
// f118, #6479):
//
//	"Creatures you control have trample.
//	 Whenever one or more nontoken artifacts enter under your control,
//	 creatures you control perpetually get +1/+1."
//
// One trigger for the batch (one or more entering together), and it gives
// +1/+1 to each creature card you control as it resolves (S7-04), so a
// creature that left in response gets nothing and one that arrived since does.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "32ca8503-b36a-48ee-9628-7d882a1f7597",
		Name:         "Legion of Clay",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.TribalKeywordGrant(effects.TribeFilter{YoursOnly: true}, "trample"),
		},
		Triggered: []game.TriggeredAbility{
			effects.WithEntryArtifact(effects.OncePerBatch(effects.On(game.EventETB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				c, ok := effects.EnteredUnderYourControl(ev, source, g, false)
				return ok && c.IsArtifact() && !c.IsToken()
			}, "Legion of Clay — creatures you control perpetually get +1/+1", func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				for _, id := range effects.CreaturesControlledByPlayer(g, item.Controller) {
					if err := effects.PerpetuallyModifyCard(ctx, id, game.ModifyPTMod(1, 1)); err != nil {
						return err
					}
				}
				return nil
			})), true),
		},
	})
}
