package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Kodama of the South Tree — Legendary Creature — Spirit {2}{G}{G}, 4/4
// (Champions of Kamigawa, #5603):
//
//	"Whenever you cast a Spirit or Arcane spell, each other creature you
//	 control gets +1/+1 and gains trample until end of turn."
//
// The ki cycle's cast trigger (ChkB1SpiritOrArcane). The creatures are the
// ones you control as it resolves, other than the Kodama (OtherThan), and the
// set is fixed then (CR 611.2c): a creature that arrives later gets nothing.
// The pump and the keyword are two until-end-of-turn records over the same set
// and both end in the cleanup step (CR 514.2).
//
// No simplification.
func init() {
	const label = "Kodama of the South Tree — each other creature you control gets +1/+1 and gains trample until end of turn"
	effects.Register(effects.Spec{
		OracleID:     "655ff78d-3e77-4c97-a1e2-bd6a3c65cd77",
		Name:         "Kodama of the South Tree",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouCast(effects.ChkB1SpiritOrArcane(), label, func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				others := effects.And(effects.Creature(), effects.YouControl(), effects.OtherThan(item.SourceCardID))
				if err := (effects.BoostUntilEOT{Match: others, Power: 1, Toughness: 1, Label: label}).Apply(ctx); err != nil {
					return err
				}
				return effects.GrantKeywordUntilEOT{Match: others, Keywords: []string{"trample"}, Label: label}.Apply(ctx)
			}),
		},
	})
}
