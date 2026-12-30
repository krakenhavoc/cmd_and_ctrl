package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Ur-Dragon — Legendary Creature — Dragon Avatar {4}{W}{U}{B}{R}{G},
// 10/10 (EDHREC rank 2641):
//
//	"Eminence — As long as The Ur-Dragon is in the command zone or on
//	 the battlefield, other Dragon spells you cast cost {1} less to cast.
//	 Flying
//	 Whenever one or more Dragons you control attack, draw that many
//	 cards, then you may put a permanent card from your hand onto the
//	 battlefield."
//
// The eminence line is ADR 0140's cost form, The Ur-Sphinx's shape
// with Dragon for Sphinx (#2802). The attack trigger is one per
// declaration (OncePerBatch), and "that many" is the Dragons declared
// in that batch, read off the log so a Dragon that died in response
// still counts (attackersOfSubtypeInTheSameBatch, shared with The
// Ur-Sphinx).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "87b22b09-4f6d-4bc5-9cfc-663e4c7c6981",
		Name:            "The Ur-Dragon",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		CostModifiers: []game.CostModifier{
			effects.Eminence(effects.CostsLess(1, "Eminence — other Dragon spells you cast cost {1} less to cast.",
				effects.YourSpell(), effects.OtherSpellOfCreatureType("Dragon"))),
		},
		Triggered: []game.TriggeredAbility{
			// #10265: "draw that many" is one card for each attacking
			// Dragon, so the bot counts the draw against its library.
			effects.TriggerWithPurpose(effects.OncePerBatch(effects.On(game.EventAttack, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.AttackDeclaredByYou(ev, source.Controller) && effects.AttackerHasSubtype(g, ev, source.TextSubtype("Dragon"))
			}, "The Ur-Dragon — draw that many cards, then you may put a permanent card from your hand onto the battlefield", urDragonDrawAndPut)),
				game.Purpose{Fires: game.FiresCreatureAttacks, FiresSubtype: "Dragon", Draws: 1}),
		},
	})
}

// urDragonDrawAndPut is the attack trigger's body.
func urDragonDrawAndPut(g *game.Game, item *game.StackItem) error {
	if item.Trigger == nil {
		return nil
	}
	n := effects.AttackersOfSubtypeInTheSameBatch(g, item.Trigger.Event, item.Controller, g.TextReaderForEffect(item).TextSubtype("Dragon"))
	ctx := effects.NewContext(g, item)
	if err := (effects.DrawCards{Player: item.Controller, N: n}).Apply(ctx); err != nil {
		return err
	}
	return effects.PutFromHandOntoBattlefield{
		Player:   item.Controller,
		Optional: true,
		Label:    "The Ur-Dragon — you may put a permanent card from your hand onto the battlefield",
	}.Apply(ctx)
}
