package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Grand Goatnapper — Legendary Creature — Goblin Rogue {2}{B}{R}, 3/4
// (Alchemy: Lorwyn Eclipsed, S82 seam S8-09, #6479):
//
//	"Spells you cast have affinity for Goats.
//	 {T}: Another target non-Goat creature perpetually becomes a Goat in
//	 addition to its other types. Then conjure a card named Goatnap into
//	 your hand. Activate only as a sorcery."
//
// The granted affinity is Witherbloom, the Balancer's shape over every
// spell you cast (CR 702.41a): {1} less for each Goat you control, counted
// as each spell is cast, and one instance per Grand Goatnapper (CR
// 702.41b). The activated ability adds the Goat creature type perpetually
// (Kami of Transmutation's perpetual type change), then conjures Goatnap, a
// catalog card. A target that is no longer legal leaves the ability with
// nothing to do (CR 608.2b), the conjure included.
//
// No simplification.
func init() {
	const name = "The Grand Goatnapper"
	effects.Register(effects.Spec{
		OracleID:     "267608ee-13d4-42cd-9ad3-670b51faa6bd",
		Name:         name,
		Completeness: effects.CompletenessFull,
		CostModifiers: []game.CostModifier{
			effects.CostsLessEach(effects.PermanentsYouControl(effects.HasSubtype("Goat")), "Spells you cast have affinity for Goats.", effects.YourSpell()),
		},
		Activated: []effects.ActivatedAbility{{
			Label:        "{T}: Another target non-Goat creature perpetually becomes a Goat in addition to its other types. Then conjure a card named Goatnap into your hand. Activate only as a sorcery.",
			Cost:         effects.TapCost(),
			SorcerySpeed: true,
			Targets:      effects.Another(effects.TargetCreature("another target non-Goat creature", effects.Not(effects.HasSubtype("Goat")))),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				id, ok := effects.B16FirstLegalTargetCard(ctx)
				if !ok {
					return nil
				}
				if err := effects.PerpetuallyModifyCard(ctx, id, game.AddSubtypesMod(ctx.TextSubtype("Goat"))); err != nil {
					return err
				}
				return effects.Do(effects.CheckConjure(name, effects.Conjure{Names: []string{"Goatnap"}, Zone: game.ZoneHand}))(g, item)
			},
		}},
	})
}
