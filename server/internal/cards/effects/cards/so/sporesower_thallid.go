package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Sporesower Thallid — Creature — Fungus {2}{G}{G}, 4/4 (Time Spiral, #5596):
//
//	"At the beginning of your upkeep, put a spore counter on each Fungus you
//	 control.
//	 Remove three spore counters from this creature: Create a 1/1 green
//	 Saproling creature token."
//
// Thallid's spore engine with the upkeep widened to every Fungus its controller
// controls (the Sporesower itself included, "Fungus" being a word of its text,
// CR 612.2): one spore counter on each as the trigger resolves, placed through
// the counter pipeline. The Saproling row is Thallid's.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "dd840d84-bc4a-4420-b8ac-99093a5aa253",
		Name:         "Sporesower Thallid",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Sporesower Thallid — put a spore counter on each Fungus you control", func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				fungus := ctx.TextSubtype("Fungus")
				for _, c := range g.BattlefieldCardsForEffect() {
					if c.Controller != item.Controller || !c.HasSubtype(fungus) {
						continue
					}
					if err := (effects.AddCounter{Target: c.InstanceID, Kind: effects.S82OldB853SporeCounter, N: 1}).Apply(ctx.AsGroupMember()); err != nil {
						return err
					}
				}
				return nil
			}),
		},
		Activated: []effects.ActivatedAbility{effects.S82OldB853SaprolingRow()},
	})
}
