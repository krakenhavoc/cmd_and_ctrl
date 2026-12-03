package cardsco

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Craving of Yeenoghu — Enchantment — Aura {2}{R} (Alchemy: Baldur's Gate,
// S82 GAP7 f113, #6479):
//
//	"Enchant creature you control
//	 Enchanted creature gets +3/+2, has haste, and attacks each combat if
//	 able.
//	 {R}: Return Craving of Yeenoghu from your graveyard to the battlefield
//	 attached to target creature you control. Craving of Yeenoghu
//	 perpetually gains "Enchanted creature gets -1/-1." Activate only as a
//	 sorcery."
//
// The graveyard ability is Gryff's Boon's: it targets a creature you control
// as it is activated; on resolution the Aura returns only if it is still in
// the graveyard and the creature is still a legal host (CR 303.4j), and it
// enters attached (CR 303.4f). Then the card perpetually gains the static
// bundle "Enchanted creature gets -1/-1" (S7-04): one more each time, and
// they stay with the card in every zone, so a returned Aura is +3/+2 with a
// -1/-1 for every return.
//
// No simplification.
const cravingOfYeenoghuGrant = "craving-of-yeenoghu/shrink"

func init() {
	effects.Register(effects.Spec{
		OracleID:     "61373613-9017-49ec-9d41-d076aeeff2c0",
		Name:         "Craving of Yeenoghu",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Targets:      effects.EnchantCreature(effects.YouControl()),
		Grants: []effects.AbilityGrant{{
			Key:    cravingOfYeenoghuGrant,
			Static: []game.StaticAbility{effects.PumpAttached(-1, -1)},
			Text:   "Enchanted creature gets -1/-1.",
		}},
		Static: []game.StaticAbility{
			effects.PumpAttached(3, 2),
			effects.GrantToAttached("haste"),
			effects.AttacksEachCombatWhere(effects.AttachedToSource),
		},
		Activated: []effects.ActivatedAbility{{
			Label:        "{R}: Return Craving of Yeenoghu from your graveyard to the battlefield attached to target creature you control. Craving of Yeenoghu perpetually gains \"Enchanted creature gets -1/-1.\" Activate only as a sorcery.",
			Cost:         effects.ManaCost("{R}"),
			Zones:        []game.ZoneKind{game.ZoneGraveyard},
			SorcerySpeed: true,
			Targets:      effects.TargetCreature("target creature you control", effects.YouControl()),
			Effect:       cravingOfYeenoghuReturn,
		}},
	})
}

func cravingOfYeenoghuReturn(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	var host uuid.UUID
	for _, lt := range ctx.LegalTargets() {
		if lt.Kind == game.TargetCard {
			host = lt.ID
			break
		}
	}
	if host == uuid.Nil {
		return nil
	}
	if z := g.FindCardZoneForEffect(item.SourceCardID); z == nil || z.Kind != game.ZoneGraveyard {
		return nil
	}
	if card, ok := g.LookupCardForEffect(item.SourceCardID); ok && effects.CanBeAttachedTo(g, item.Controller, card, host) {
		if err := (effects.ReturnFromGraveyardTogether{
			Targets:    []uuid.UUID{item.SourceCardID},
			AttachedTo: game.TargetRef{Kind: game.TargetCard, ID: host},
		}).Apply(ctx); err != nil {
			return err
		}
	}
	return effects.PerpetuallyModifyCard(ctx, item.SourceCardID, game.GrantAbilitiesMod(cravingOfYeenoghuGrant))
}
