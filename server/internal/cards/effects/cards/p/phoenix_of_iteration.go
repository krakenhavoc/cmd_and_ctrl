package cardsp

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Phoenix of Iteration — Creature — Elemental Phoenix {U}{R}, 2/1 (Alchemy:
// Strixhaven, S82 GAP7 f131, #6479):
//
//	"Flying
//	 Opus — Whenever you cast an instant or sorcery spell, Phoenix of
//	 Iteration perpetually gets +1/+1. If five or more mana was spent to
//	 cast that spell, you may exile Phoenix of Iteration, then return it to
//	 the battlefield tapped under its owner's control. This ability also
//	 triggers if this card is in your graveyard."
//
// Molten-Core Maestro's cast trigger, reading the mana spent off the
// payment record as the spell is cast, watching from the battlefield and
// the graveyard (CR 113.6). The perpetual +1/+1 is unconditional (S7-04).
// With five or more mana the controller is asked whether to exile it; if
// yes it is exiled from wherever it is (the battlefield or a graveyard) and
// returns tapped under its owner's control, a new object that keeps its
// perpetual changes.
//
// No simplification.
func init() {
	const label = "Phoenix of Iteration — Opus: this creature perpetually gets +1/+1; if five or more mana was spent, you may exile it, then return it to the battlefield tapped"
	t := effects.On(game.EventCast, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		return effects.InstantOrSorceryCastByYou(ev, source, g)
	}, label, effects.Do(
		effects.Instruction(func(ctx *effects.Context) error {
			// The card is on the battlefield or in a graveyard; the change
			// is the card's own wherever it is, so no zone is asked.
			return effects.PerpetuallyModifyCard(ctx, ctx.Source(), game.ModifyPTMod(1, 1))
		}),
		effects.Instruction(func(ctx *effects.Context) error {
			if ctx.Item == nil || ctx.Item.Params.Amount < 5 {
				return nil
			}
			z := ctx.Game.FindCardZoneForEffect(ctx.Source())
			if z == nil || (z.Kind != game.ZoneBattlefield && z.Kind != game.ZoneGraveyard) {
				return nil
			}
			return effects.PickOption{
				Question: "Phoenix of Iteration — exile it, then return it to the battlefield tapped?",
				Options:  []game.ChoiceOption{{Label: "Exile it and return it tapped"}, {Label: "Don't"}},
				ThenKey:  phoenixOfIterationReturn,
				Carry:    []uuid.UUID{ctx.Source()},
				WithItem: true,
			}.Apply(ctx)
		}),
	))
	t.Zones = []game.ZoneKind{game.ZoneBattlefield, game.ZoneGraveyard}
	t.Build = func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
		item := game.NewTriggeredItem(source, label)
		item.Params.Amount = g.StackItemPaidForEffect(ev.CardID).Spent().Total()
		return item
	}
	effects.Register(effects.Spec{
		OracleID:        "3dfa396a-e7d6-4a26-8531-950adec1b420",
		Name:            "Phoenix of Iteration",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		ReadsManaSpent:  game.ReadsYourCasts,
		Triggered:       []game.TriggeredAbility{t},
	})
}

// phoenixOfIterationReturn is the answer to the "you may": the Phoenix, if
// it is still on the battlefield or in a graveyard, is exiled and returns
// tapped under its owner's control. An on-disk key: never renamed.
var phoenixOfIterationReturn = effects.OptionPickThen("option-pick/gap7-f131-phoenix-of-iteration-return", func(ctx *effects.Context, r game.OptionPicked) error {
	if r.Index != 0 || len(r.Carry) == 0 {
		return nil
	}
	id := r.Carry[0]
	z := ctx.Game.FindCardZoneForEffect(id)
	if z == nil || (z.Kind != game.ZoneBattlefield && z.Kind != game.ZoneGraveyard) {
		return nil
	}
	c, ok := ctx.Game.LookupCardForEffect(id)
	if !ok {
		return nil
	}
	return effects.Flicker{Target: id, Controller: c.Owner, Tapped: true}.Apply(ctx)
})
