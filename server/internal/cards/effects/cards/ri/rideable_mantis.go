package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Rideable Mantis — Creature — Insect Mount {2}{W}, 3/3 (Unknown Event, S82 gap7
// f068, #6479):
//
//	"Whenever Rideable Mantis attacks, it gains flying until end of turn if it was
//	 saddled by a blue creature this turn. It gains trample until end of turn if it
//	 was saddled by a red creature this turn. If it was saddled by a white creature
//	 this turn, untap it.
//	 Saddle 1"
//
// Saddle (CR 702.171) and the three colour checks, read as the trigger resolves
// off this turn's saddle records for this object (CreaturesThatSaddledForEffect):
// the saddling creatures still on the battlefield, read through the layered view.
// A creature of two colours counts for each.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "92bd07be-3ed2-41de-a08c-95ba66b044d7",
		Name:         "Rideable Mantis",
		Completeness: effects.CompletenessFull,
		Activated:    []effects.ActivatedAbility{effects.Saddle(1)},
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisAttacks("Rideable Mantis — flying if saddled by a blue creature, trample if by a red one, untap if by a white one",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					if !effects.SourceIsStillThisPermanent(g, item) {
						return nil
					}
					ref, ok := ctx.SourceRef()
					if !ok {
						return nil
					}
					var blue, red, white bool
					for _, id := range g.CreaturesThatSaddledForEffect(ref) {
						c, ok := g.LookupCardForEffect(id)
						if !ok {
							continue
						}
						for _, col := range c.Effective().Colors {
							switch col {
							case "U":
								blue = true
							case "R":
								red = true
							case "W":
								white = true
							}
						}
					}
					if blue {
						if err := (effects.GrantKeywordUntilEOT{Target: item.SourceCardID, Keywords: []string{"flying"}}).Apply(ctx); err != nil {
							return err
						}
					}
					if red {
						if err := (effects.GrantKeywordUntilEOT{Target: item.SourceCardID, Keywords: []string{"trample"}}).Apply(ctx); err != nil {
							return err
						}
					}
					if white {
						return effects.UntapTarget{Target: item.SourceCardID}.Apply(ctx)
					}
					return nil
				}),
		},
	})
}
