package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ms. Bumbleflower, No Longer Kind — Legendary Creature — Rabbit Horror
// {2}{B}{R}, 5/1 (S82 GAP9 h013, seam S9-06, #6479):
//
//	"Menace
//	 When Ms. Bumbleflower enters, you become the head chef. (It's like the
//	 monarch but you create a Food token rather than draw a card.)
//	 Whenever you cast a spell, each opponent blights 1. The blighted
//	 creature loses flying until end of turn. If this is the second spell
//	 you've cast this turn and you're the head chef, each opponent gets a
//	 poison counter."
//
// The head chef is game.head_chef.go: the monarch's two inherent triggers
// with a Food for the draw, one head chef at a time, and the monarch's
// leave-the-game rule. "You become the head chef" is BecomeHeadChef.
//
// The cast trigger: each opponent blights 1 (Blight, each choosing a
// creature they control, in APNAP order; CR 701.68), each creature so
// blighted loses flying until end of turn (CR 701.68c's "blighted
// creature"; one per opponent who blighted, none if it is gone). "This is
// the second spell you've cast this turn" is the triggering spell's place
// in your turn's casts, frozen as the ability triggers (Params.Amount);
// "you're the head chef" is read as the ability resolves. Then each
// opponent gets a poison counter, placed by you.
//
// No simplification.
func init() {
	const name = "Ms. Bumbleflower, No Longer Kind"
	const castLabel = name + " — each opponent blights 1"
	effects.Register(effects.Spec{
		OracleID:        "fccab581-b198-46aa-97bb-b4ae5e97f7a4",
		Name:            name,
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"menace"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters(name+" — you become the head chef", effects.Do(effects.BecomeHeadChef{})),
			{
				Watches:   []game.EventKind{game.EventCast},
				AppliesTo: effects.YouCast(nil),
				Key:       castLabel,
				Build: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
					item := game.NewTriggeredItem(source, castLabel)
					item.Params.Amount = g.CastTallyFor(ev.Actor).Total
					return item
				},
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					return effects.Blight{N: 1, Players: ctx.Opponents(), Then: bumbleflowerBlighted,
						Nums: []int{item.Params.Amount}}.Apply(ctx)
				},
			},
		},
	})
}

// bumbleflowerBlighted is the rest of the cast trigger after the blight.
// An on-disk key.
var bumbleflowerBlighted = effects.RegisterBlighted("blight/s82-seam9-06-ms-bumbleflower", func(ctx *effects.Context, d effects.BlightDone) error {
	for _, id := range d.Creatures {
		if !ctx.Game.Battlefield.Contains(id) {
			continue
		}
		if err := effects.UntilEndOfTurn(ctx, id, nil, "Ms. Bumbleflower — loses flying", game.RemoveKeywordsMod("flying")); err != nil {
			return err
		}
	}
	if len(d.Nums) == 0 || d.Nums[0] != 2 || !ctx.Game.IsHeadChefForEffect(ctx.Controller()) {
		return nil
	}
	for _, opp := range ctx.Opponents() {
		if err := ctx.Game.AddPlayerCounterByForEffect(ctx.Controller(), opp, game.CounterPoison, 1); err != nil {
			return err
		}
	}
	return nil
})
