package cardsg

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Gilt-Leaf Archdruid — Creature — Elf Druid {3}{G}{G}, 3/3 (Morningtide, #5592):
//
//	"Whenever you cast a Druid spell, you may draw a card.
//	 Tap seven untapped Druids you control: Gain control of all lands target
//	 player controls."
//
// Primordial Sage's optional cast draw over Druid spells (the type is a word of
// the Archdruid's text). The ability's cost is Baylen's TapOthers with a count
// of seven and a Druid filter: it is not the {T} symbol, so summoning sickness
// does not stop it, and the Archdruid may be one of the seven, since it is a
// Druid itself. The lands are those the target player controls as the ability
// resolves, taken for good (no duration, CR 611.2b).
//
// No simplification.
func init() {
	const name = "Gilt-Leaf Archdruid"
	effects.Register(effects.Spec{
		OracleID:     "0bd5cce9-364f-4d0d-85cb-1a0e09b4f015",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			// #8385: what each such cast gives, so the bot prices it by the tribe.
			effects.TriggerWithPurpose(effects.OptionalDraw(
				effects.WheneverYouCast(effects.Subtype("Druid"), name+" — draw a card",
					func(g *game.Game, item *game.StackItem) error {
						return effects.DrawCards{Player: item.Controller, N: 1}.Apply(effects.NewContext(g, item))
					}),
				name+" — draw a card?", 1),
				game.Purpose{Fires: game.FiresYouCast, FiresSubtype: "Druid", Draws: 1}),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "Tap seven untapped Druids you control: Gain control of all lands target player controls.",
			Purpose: game.Purpose{Answers: game.AnswerRemove},
			Cost: game.AbilityCost{TapOthers: &game.TapOthersCost{
				Count:  7,
				Filter: effects.TargetPermanent("seven untapped Druids you control", effects.Subtype("Druid")),
				Label:  "seven untapped Druids you control",
			}},
			Targets: effects.TargetPlayer("target player"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				who := effects.TargetedPlayer(ctx)
				if who == uuid.Nil {
					return nil
				}
				for _, c := range g.BattlefieldCardsForEffect() {
					if c.Controller != who || !c.IsLand() {
						continue
					}
					if err := (effects.GainControl{Target: c.InstanceID, Duration: game.IndefiniteDuration(), Label: name + " — gain control of all lands"}).Apply(ctx.AsGroupMember()); err != nil {
						return err
					}
				}
				return nil
			},
		}},
	})
}
