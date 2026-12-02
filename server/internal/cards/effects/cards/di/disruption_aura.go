package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Disruption Aura — Enchantment — Aura {2}{U} (Fifth Dawn, #5604):
//
//	"Enchant artifact
//	 Enchanted artifact has 'At the beginning of your upkeep, sacrifice this
//	 artifact unless you pay its mana cost.'"
//
// Pendrell Flux's grant over an artifact. The upkeep is the artifact's
// controller's; it asks for the artifact's own mana cost and sacrifices it
// when the cost is not paid, or when it has none (a token, a {0} artifact
// is paid for nothing).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "af8fba92-f7e5-485d-a1da-a30c46a3992e",
		Name:         "Disruption Aura",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPermanent("enchant artifact", effects.Artifact()),
		Purpose:      game.Purpose{Aura: game.AuraHarm},
		Grants: []effects.AbilityGrant{{
			Key: disruptionAuraGrant,
			Triggered: []game.TriggeredAbility{
				effects.AtYourUpkeep("Disruption Aura — sacrifice this artifact unless you pay its mana cost", disruptionAuraUpkeep),
			},
			Text: "At the beginning of your upkeep, sacrifice this artifact unless you pay its mana cost.",
		}},
		Static: []game.StaticAbility{effects.GrantAbilitiesToAttached(disruptionAuraGrant)},
	})
}

const disruptionAuraGrant = "disruption-aura/upkeep-sacrifice-unless-pay"

func disruptionAuraUpkeep(g *game.Game, item *game.StackItem) error {
	if effects.SourceIsNewObject(g, item) || !effects.OnBattlefield(g, item.SourceCardID) {
		return nil
	}
	c, ok := g.LookupCardForEffect(item.SourceCardID)
	if !ok {
		return nil
	}
	ctx := effects.NewContext(g, item)
	if c.ManaCost == "" {
		return effects.SacrificePermanent{Target: item.SourceCardID}.Apply(ctx)
	}
	return effects.UpkeepPayUnless{
		Chooser:  item.Controller,
		Cost:     c.ManaCost,
		Question: "Disruption Aura — pay " + c.ManaCost + ", or sacrifice this artifact?",
		Else:     disruptionAuraSacrifice,
	}.Apply(ctx)
}

var disruptionAuraSacrifice = effects.PayUnlessBranches("pay-unless/disruption-aura-sacrifice", nil,
	func(ctx *effects.Context, _ game.PayUnlessAnswer) error {
		if effects.SourceIsNewObject(ctx.Game, ctx.Item) {
			return nil
		}
		return effects.SacrificeThisIfStillOnBattlefield(ctx.Game, ctx.Item)
	})
