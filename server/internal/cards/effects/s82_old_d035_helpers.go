package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d035_helpers.go — shared shapes of gap batch d035 (S82 OLD, #5609).
// A file of its own, so concurrent batches never collide.

// OldD035BecomesTypeOfYourChoice is the effect of "{1}: This creature becomes
// the creature type of your choice until end of turn." (Mistform Seaswift,
// Mistform Wakecaster): the controller names a creature type as it resolves and
// the source's creature types are replaced by it (CR 205.1a) until cleanup.
func OldD035BecomesTypeOfYourChoice(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	ChooseCreatureTypeTail(g, ctx.Controller(), ctx.Source(), "Choose a creature type: this creature becomes that type until end of turn",
		ctx.ItemTail(oldD035SelfBecomes))
	return nil
}

// oldD035SelfBecomes applies the chosen type to the source. An on-disk key:
// never renamed, never reused.
var oldD035SelfBecomes = CreatureTypeChosen("then/old-d035-self-becomes-type", func(ctx *Context, t string, _ game.TailOutcome) error {
	id := ctx.Source()
	if id == uuid.Nil || ctx.IsNewSourceObject(id) {
		return nil
	}
	return UntilEndOfTurn(ctx, id, nil, "becomes the creature type of your choice until end of turn", game.SetCreatureTypesMod(t))
})

// OldD035ChooseTypeYourCreaturesBecome is "Choose a creature type. Each creature
// you control becomes that type until end of turn." (Mistform Wakecaster): the
// creatures are those the controller has as it resolves (CR 611.2c).
func OldD035ChooseTypeYourCreaturesBecome(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	ChooseCreatureTypeTail(g, ctx.Controller(), ctx.Source(), "Choose a creature type: each creature you control becomes that type until end of turn",
		ctx.ItemTail(oldD035TeamBecomes))
	return nil
}

var oldD035TeamBecomes = CreatureTypeChosen("then/old-d035-your-creatures-become-type", func(ctx *Context, t string, _ game.TailOutcome) error {
	return UntilEndOfTurn(ctx, uuid.Nil, And(Creature(), YouControl()), "each creature you control becomes the chosen type until end of turn", game.SetCreatureTypesMod(t))
})

// OldD035AddsTypeOfYourChoice is the effect of the granted "{1}: This permanent
// becomes the creature type of your choice in addition to its other types until
// end of turn." (Mistform Sliver): the permanent that has the ability gains the
// chosen type without losing any.
func OldD035AddsTypeOfYourChoice(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	ChooseCreatureTypeTail(g, ctx.Controller(), ctx.Source(), "Choose a creature type: this permanent becomes that type in addition to its other types until end of turn",
		ctx.ItemTail(oldD035SelfGains))
	return nil
}

var oldD035SelfGains = CreatureTypeChosen("then/old-d035-self-gains-type", func(ctx *Context, t string, _ game.TailOutcome) error {
	id := ctx.Source()
	if id == uuid.Nil || ctx.IsNewSourceObject(id) {
		return nil
	}
	return UntilEndOfTurn(ctx, id, nil, "becomes the creature type of your choice in addition to its other types until end of turn", game.AddSubtypesMod(t))
})

// OldD035GetsPerFaceDownCreature is "This creature gets +N/+N for each face-down
// creature on the battlefield" (Primal Whisperer): a layer 7c bonus to the
// source alone, counted live over every player's face-down creatures. A
// face-down Whisperer has no abilities (CR 708.2), so it is never counted
// among its own bonus.
func OldD035GetsPerFaceDownCreature(n int) game.StaticAbility {
	return game.StaticAbility{
		Label:    "This creature gets " + SignedPT(n, n) + " for each face-down creature on the battlefield.",
		Layer:    game.Layer7PT,
		SubLayer: game.SubLayer7C_Modify,
		AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
			return target.InstanceID == source.InstanceID
		},
		Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
			down := 0
			for i := range g.Battlefield.Cards {
				if !g.SeesForEffect(source.Controller, &g.Battlefield.Cards[i]) {
					continue
				}
				if g.Battlefield.Cards[i].FaceDown && g.Battlefield.Cards[i].IsCreature() {
					down++
				}
			}
			c.Power += n * down
			c.Toughness += n * down
		},
	}
}

// OldD035PlanarGuide is "Exile all creatures. At the beginning of the next end
// step, return those cards to the battlefield under their owners' control."
// (Planar Guide): every creature on the battlefield as it resolves, the Guide
// already exiled as a cost, goes in one exile and comes back together; tokens
// do not return (CR 111.7).
func OldD035PlanarGuide(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	var ids []uuid.UUID
	for _, c := range MatchingBattlefield(ctx, Creature()) {
		ids = append(ids, c.InstanceID)
	}
	return ExileCardsThenScheduleReturn(ctx, ids, "Planar Guide — return the exiled creatures")
}
