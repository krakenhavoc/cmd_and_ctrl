package cardse

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Elvish Soultiller — Creature — Elf Mutant {3}{G}{G}, 5/4 (Legions, S82 gap
// batch d032, #5609):
//
//	"When this creature dies, choose a creature type. Shuffle all creature cards
//	 of that type from your graveyard into your library."
//
// Bloodline Bidding's creature-type choice, made as the trigger resolves
// (CR 608.2d): its controller names the type, then every creature card of it in
// their graveyard goes into their library and the library is shuffled (CR
// 701.24). The Soultiller is in the graveyard by then and goes too if it is an
// Elf or a Mutant that was named.
//
// No simplification.
func init() {
	const label = "Elvish Soultiller — choose a creature type; shuffle all creature cards of that type from your graveyard into your library"
	effects.Register(effects.Spec{
		OracleID:     "10b0b60f-9976-41f9-855b-1786b6f86f55",
		Name:         "Elvish Soultiller",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisDies(label, func(g *game.Game, item *game.StackItem) error {
				effects.ChooseCreatureTypeTail(g, item.Controller, item.SourceCardID, "Elvish Soultiller — choose a creature type",
					game.KeyedTail{Ref: elvishSoultillerTypeChosen, Player: item.Controller, Source: item.SourceCardID})
				return nil
			}),
		},
	})
}

// elvishSoultillerTypeChosen is the tail after the choice. An on-disk key: never
// renamed, never reused.
var elvishSoultillerTypeChosen = effects.CreatureTypeChosen("then/s82-old-d032-elvish-soultiller-type-chosen", func(ctx *effects.Context, t string, o game.TailOutcome) error {
	p := ctx.Game.PlayerByIDForEffect(o.Tail.Player)
	if p == nil {
		return nil
	}
	var ids []uuid.UUID
	if p.Graveyard != nil {
		for _, c := range p.Graveyard.Cards {
			if c.IsCreature() && c.HasSubtypeWord(t) {
				ids = append(ids, c.InstanceID)
			}
		}
	}
	for _, id := range ids {
		if err := (effects.ReturnFromGraveyard{Target: id, Dest: game.ZoneLibrary}).Apply(ctx); err != nil {
			return err
		}
	}
	return effects.ShuffleLibrary{Player: o.Tail.Player}.Apply(ctx)
})
