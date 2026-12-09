package cardsh

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Highway Reaver — Creature — Scorpion Dragon {2}{B}{R}, 4/4 (Alchemy:
// Aetherdrift, S82 GAP11 k003, seam S11-03, #6479):
//
//	"Flying
//	 Start your engines!
//	 Whenever this creature enters or attacks, target creature card in your
//	 graveyard without unearth perpetually gains unearth. The unearth cost is
//	 equal to its mana cost.
//	 Max speed — You may pay {0} rather than pay the unearth cost of the first
//	 unearth ability you activate each turn."
//
// One trigger, two events (WhenThisEntersOrAttacks). The target is a creature
// card you own in your graveyard with no unearth ability, printed or gained
// (game.HasUnearthForEffect). The gained unearth is a graveyard bundle whose
// row is effects.Unearth priced at the card's own mana cost (ItsManaCost,
// Varolz's), carried perpetually by the card (S7-04), so it follows the card
// into every zone and is activated from the graveyard (CR 702.84a).
//
// The max speed ability is a CR 118.9 alternative cost for an activated
// ability, the shape Kíli the Resourceful's equip clause has
// (game/equip_cost_alternative.go): while its controller has max speed
// (CR 702.179e) and has activated no unearth ability this turn, each unearth
// ability of theirs has a {0} twin row; either row counts as the turn's first
// (S11-03, PlayerTurnTally.UnearthActivations). It reaches every unearth
// ability, not only the ones this card gave.
//
// No simplification.
const highwayReaverGrant = "highway-reaver/unearth"

func highwayReaverWithoutUnearth() effects.CardPredicate {
	return func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return !game.HasUnearthForEffect(c) }
}

func init() {
	unearth := effects.Unearth("")
	unearth.Label = "Unearth — its mana cost (Return this card from your graveyard to the battlefield. " +
		"It gains haste. Exile it at the beginning of the next end step or if it would leave the battlefield. " +
		"Activate only as a sorcery.)"
	unearth.Cost = effects.ItsManaCost()
	effects.Register(effects.Spec{
		OracleID:        "7dc02e86-eb1a-4364-95b3-503b021cad30",
		Name:            "Highway Reaver",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", effects.StartYourEngines},
		Grants: []effects.AbilityGrant{{
			Key:       highwayReaverGrant,
			Zone:      game.ZoneGraveyard,
			Activated: []effects.ActivatedAbility{unearth},
			Text:      "Unearth. The unearth cost is equal to its mana cost.",
		}},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenThisEntersOrAttacks("Highway Reaver — target creature card in your graveyard without unearth perpetually gains unearth",
				func(g *game.Game, item *game.StackItem) error {
					t, ok := effects.FirstLegalTarget(effects.NewContext(g, item))
					if !ok || t.Kind != game.TargetCard {
						return nil
					}
					return g.PerpetuallyModifyForEffect(t.ID, "Highway Reaver", game.GrantAbilitiesMod(highwayReaverGrant))
				}),
				effects.TargetCardInGraveyard("target creature card in your graveyard without unearth", effects.YouOwn(), effects.Creature(), highwayReaverWithoutUnearth())),
		},
		UnearthCostAlternatives: []game.EquipCostAlternative{{
			Label:         "Max speed — You may pay {0} rather than pay the unearth cost of the first unearth ability you activate each turn.",
			Cost:          "{0}",
			FirstEachTurn: true,
			Condition:     effects.YouHaveMaxSpeed,
		}},
	})
}
