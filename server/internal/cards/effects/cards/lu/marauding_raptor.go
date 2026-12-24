package cardslu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Marauding Raptor — Creature — Dinosaur {1}{R}, 2/3 (Lost Caverns of
// Ixalan Commander):
//
//	"Creature spells you cast cost {1} less to cast.
//	 Whenever another creature you control enters, this creature deals 2
//	 damage to it. If a Dinosaur is dealt damage this way, this creature
//	 gets +2/+0 until end of turn."
//
// The discount is a cost modifier (CR 601.2f). The trigger fires once for
// each creature that enters under your control, including a token and
// including a Dinosaur; the damage is dealt to the creature that entered,
// and only a Dinosaur that actually took damage (a prevented hit does not
// count, CR 120.3) pumps the Raptor. The pump is a continuation told what
// the creature took, so a prompt in the damage window does not lose it.
func init() {
	const label = "Marauding Raptor — 2 damage to the creature that entered; +2/+0 if it is a Dinosaur"
	effects.Register(effects.Spec{
		OracleID:     "b3fe2f61-c58e-4ebc-a5e3-99d6b6f62caf",
		Name:         "Marauding Raptor",
		Completeness: effects.CompletenessFull,
		CostModifiers: []game.CostModifier{
			effects.DeclaresDiscount(effects.CostsLess(1, "Creature spells you cast cost {1} less to cast.", effects.YourSpell(), effects.CreatureSpell()),
				game.SpellDiscount{Amount: 1, TypeWords: "Creature"}),
		},
		Triggered: []game.TriggeredAbility{
			// #7183: the 2 damage to each creature entering is declared,
			// so a bot does not make a 1/1 token that dies at once.
			effects.TriggerWithPurpose(effects.On(game.EventETB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				c, ok := effects.EnteredUnderYourControl(ev, source, g, true)
				return ok && c.IsCreature()
			}, label, maraudingRaptorDamage), game.Purpose{Fires: game.FiresCreatureEnters, EnteringDamage: 2}),
		},
	})
}

func maraudingRaptorDamage(g *game.Game, item *game.StackItem) error {
	if item.Trigger == nil {
		return nil
	}
	ctx := effects.NewContext(g, item)
	return effects.DealDamageThen(ctx, item.Trigger.Event.CardID, 2, effects.ItemRecipient(item, maraudingRaptorDealt))
}

var maraudingRaptorDealt = effects.RecipientTail("recipient/marauding-raptor-dinosaur-pump", func(ctx *effects.Context, target uuid.UUID, dealt int, _ game.TailOutcome) error {
	if dealt <= 0 || !effects.OnBattlefield(ctx.Game, ctx.Source()) {
		return nil
	}
	c, ok := ctx.Game.LookupCardForEffect(target)
	src, srcOK := ctx.Game.LookupCardForEffect(ctx.Source())
	if !ok || !srcOK || !c.HasSubtype(src.TextSubtype("Dinosaur")) {
		return nil
	}
	return effects.BoostUntilEOT{Target: ctx.Source(), Power: 2, Label: "Marauding Raptor — +2/+0"}.Apply(ctx)
})
