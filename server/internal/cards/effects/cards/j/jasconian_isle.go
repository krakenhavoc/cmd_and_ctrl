package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Jasconian Isle — Land Creature — Island Fish, 3/4 (Mystery Booster 2
// playtest, S82 gap7 f040, #6479):
//
//	"(Jasconian Isle isn't a spell, it's affected by summoning sickness, it's
//	 blue, and it has "{T}: Add {U}.")
//	 Jasconian Isle enters tapped.
//	 Jasconian Isle doesn't untap during your untap step.
//	 At the beginning of your upkeep, you may pay {U}{U}. If you do, untap
//	 Jasconian Isle."
//
// The parenthetical restates what the type line gives: it is a land, so it is
// not cast; it is a creature, so summoning sickness applies to its {T} ability;
// the Island type gives {T}: Add {U} (CR 305.6); and it is blue, which the card
// carries as a colour indicator the data lacks, so a layer-5 self static sets it.
// The rest is Island Fish Jasconius' untap clause with {U}{U}: the untap step
// restriction and an upkeep MayPay.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:              "02b91673-48f0-44ad-b7dd-5ee81affbd67",
		Name:                  "Jasconian Isle",
		Completeness:          effects.CompletenessFull,
		Replacements:          []game.ReplacementEffect{effects.SelfEntersTapped()},
		UntapStepRestrictions: []game.UntapStepRestriction{effects.DoesntUntapDuringYourUntapStep()},
		Static: []game.StaticAbility{{
			Label: "Jasconian Isle is blue.",
			Layer: game.Layer5Color,
			AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return target.InstanceID == source.InstanceID
			},
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
				c.Colors = []string{"U"}
			},
		}},
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Jasconian Isle — you may pay {U}{U} to untap it",
				func(g *game.Game, item *game.StackItem) error {
					return effects.MayPay{
						Chooser:  item.Controller,
						Cost:     "{U}{U}",
						Question: "Jasconian Isle — pay {U}{U} to untap it?",
						Then:     jasconianIslePaid,
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

var jasconianIslePaid = effects.PayUnlessBranches("pay-unless/jasconian-isle-untap",
	func(ctx *effects.Context, _ game.PayUnlessAnswer) error {
		if !effects.OnBattlefield(ctx.Game, ctx.Item.SourceCardID) {
			return nil
		}
		return effects.UntapTarget{Target: ctx.Item.SourceCardID}.Apply(ctx)
	}, nil)
