package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Hakbal of the Surging Soul — Legendary Creature — Merfolk Scout
// {2}{G}{U}, 3/3 (The Lost Caverns of Ixalan Commander, #5425):
//
//	"At the beginning of combat on your turn, each Merfolk creature you
//	 control explores. (Reveal the top card of your library. Put that card
//	 into your hand if it's a land. Otherwise, put a +1/+1 counter on the
//	 exploring creature, then put the card back or put it into your
//	 graveyard.)
//	 Whenever Hakbal attacks, you may put a land card from your hand onto
//	 the battlefield. If you don't, draw a card."
//
// The Merfolk are read as the first ability resolves, through the layered
// view, and they explore one at a time in an order you choose as you go
// (CR 701.44d, game.ExploreEachForEffect): each explore finishes, its
// graveyard question answered, before you choose the next, so you know
// whether a nonland card is still on top when you pick who gets it.
//
// The attack trigger is PutFromHandOntoBattlefield, optional, and the
// shared "If you don't, draw a card" tail: a declined offer, a hand with
// no land and an entry a replacement cancelled all draw. Putting a land
// onto the battlefield is not playing one (CR 305.2).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "687e772a-cdfe-41fd-a066-6cb3aee04193",
		Name:         "Hakbal of the Surging Soul",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			// #6809: what one firing does, declared for a bot's price of
			// a copy (Strionic Resonator): a +1/+1 counter on each
			// Merfolk. An explore that reveals a land puts that land in
			// hand instead, a card worth at least the counter, so the
			// counter is the floor of either outcome.
			effects.TriggerWithPurpose(effects.AtBeginningOfYourCombat("Hakbal of the Surging Soul — each Merfolk creature you control explores",
				hakbalEachMerfolkExplores), game.Purpose{Fires: game.FiresYourCombat, TeamCounters: 1, TeamSubtype: "Merfolk"}),
			effects.WheneverThisAttacks("Hakbal of the Surging Soul — you may put a land card from your hand onto the battlefield. If you don't, draw a card",
				hakbalLandOrDraw),
		},
	})
}

// hakbalEachMerfolkExplores is the combat trigger.
func hakbalEachMerfolkExplores(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	merfolk := ctx.TextSubtype("Merfolk")
	var explorers []game.ObjectRef
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller == ctx.Controller() && c.IsCreature() && c.HasSubtype(merfolk) {
			explorers = append(explorers, game.ObjectRef{ID: c.InstanceID, Epoch: c.ObjectEpoch})
		}
	}
	return g.ExploreEachForEffect(ctx.Source(), explorers, ctx.Controller())
}

// hakbalLandOrDraw is the attack trigger: the optional put, then the draw
// if no card arrived.
func hakbalLandOrDraw(g *game.Game, item *game.StackItem) error {
	return effects.PutFromHandOntoBattlefield{
		Match:        effects.Land(),
		Optional:     true,
		Label:        "Hakbal of the Surging Soul — you may put a land card from your hand onto the battlefield",
		ThenTail:     effects.MshA6OriginDrawIfNone,
		DeclineDraws: 1,
	}.Apply(effects.NewContext(g, item))
}
