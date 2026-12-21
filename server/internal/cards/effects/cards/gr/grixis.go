package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Grixis — Plane — Alara (Planechase Anthology, S82 seam S8-09, #6479):
//
//	"Blue, black, and/or red creature cards in your graveyard have unearth.
//	 The unearth cost is equal to the card's mana cost. (Pay the card's mana
//	 cost: Return it to the battlefield. The creature gains haste. Exile it at
//	 the beginning of the next end step or if it would leave the battlefield.
//	 Unearth only as a sorcery.)
//	 Whenever chaos ensues, put target creature card from a graveyard onto
//	 the battlefield under your control."
//
// A plane (ADR 0216 §6). The static is The Cave of Skulls' graveyard grant
// read from the command zone (CR 901.7): the unearth row (CR 702.84a) on
// every creature card the planar controller owns in their graveyard that is
// at least one of blue, black or red, priced at that card's own mana cost
// (ItsManaCost), so a new planar controller (CR 901.6) gets it and a plane
// planeswalked away from takes it with it. The chaos ability targets a
// creature card in any graveyard as it goes on the stack (none: it is
// removed, CR 603.3d) and puts it onto the battlefield under the planar
// controller's control, whoever owns it.
//
// No simplification.
func init() {
	const grant = "grixis/unearth"
	unearth := effects.Unearth("")
	unearth.Label = "Unearth — its mana cost: Return this card from your graveyard to the battlefield. It gains haste. " +
		"Exile it at the beginning of the next end step or if it would leave the battlefield. Activate only as a sorcery."
	unearth.Cost = effects.ItsManaCost()
	effects.Register(effects.Spec{
		OracleID:     "1aaa60e4-47a8-4255-8a09-5f00922ccf6d",
		Name:         "Grixis",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key:       grant,
			Zone:      game.ZoneGraveyard,
			Activated: []effects.ActivatedAbility{unearth},
			Text:      "Unearth. The unearth cost is equal to the card's mana cost.",
		}},
		Static: []game.StaticAbility{
			// "Blue, black, and/or red" are words of the plane's text (CR
			// 612.2), read through the source.
			effects.Labelled(effects.GrantAbilitiesInZone(game.ZoneGraveyard, func(c *game.Card, _ *game.Game, source *game.Card) bool {
				if source == nil || c.Owner != source.Controller || !c.IsCreature() {
					return false
				}
				for _, col := range source.TextColors("U", "B", "R") {
					if c.HasColor(col) {
						return true
					}
				}
				return false
			}, grant),
				"Blue, black, and/or red creature cards in your graveyard have unearth. The unearth cost is equal to the card's mana cost."),
		},
		Triggered: []game.TriggeredAbility{
			// #7071: the pick is reanimated, whoever owns the graveyard.
			effects.TriggerWithPurpose(effects.Targeting(
				effects.WheneverChaosEnsues("Grixis — put target creature card from a graveyard onto the battlefield under your control",
					func(g *game.Game, item *game.StackItem) error {
						ctx := effects.NewContext(g, item)
						_, _ = effects.ReanimateSingleTarget(ctx, ctx.Controller())
						return nil
					}),
				effects.TargetCreatureInAnyGraveyard()), effects.ForTargets(effects.Reanimates(0))),
		},
	})
}
