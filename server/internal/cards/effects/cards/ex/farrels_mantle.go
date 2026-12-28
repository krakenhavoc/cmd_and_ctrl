package cardsex

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Farrel's Mantle — Enchantment — Aura {2}{W}:
//
//	"Enchant creature
//	 Whenever enchanted creature attacks and isn't blocked, its controller
//	 may have it deal damage equal to its power plus 2 to another target
//	 creature. If that player does, the attacking creature assigns no combat
//	 damage this turn."
//
// #3531: the trigger is the Aura's own and so is its target (another creature
// than the enchanted one, chosen by the Aura's controller), but the "may" is
// the enchanted creature's controller's, who may be someone else. The damage
// is dealt by the enchanted creature, with its power as the ability resolves;
// that is the creature that attacked, wherever the Aura is by then.
//
// No simplifications.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ffae3ff4-67f7-4e41-b166-c63f88c7aa08",
		Name:         "Farrel's Mantle",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Triggered: []game.TriggeredAbility{
			{
				Watches:     []game.EventKind{game.EventBlockersDeclared},
				AppliesTo:   effects.EnchantedCreatureAttacksAndIsNotBlocked,
				TargetsFrom: farrelsMantleTarget,
				Key:         farrelsMantleLabel,
				Build:       effects.NamingTheEnchantedCreature(farrelsMantleLabel),
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					host, ok := effects.NamedEnchantedCreature(ctx)
					if !ok {
						return nil
					}
					hc, _ := g.LookupCardForEffect(host.ID)
					target := effects.FirstLegalCardTarget(ctx)
					return effects.MayChoice{
						Player:   hc.Controller,
						Question: "Farrel's Mantle — have the enchanted creature deal damage equal to its power plus 2 to the target creature? (if you do, it assigns no combat damage this turn)",
						Then:     farrelsMantleAnswer,
						Carry:    []uuid.UUID{host.ID, target},
					}.Apply(ctx)
				},
			},
		},
	})
}

const farrelsMantleLabel = "Farrel's Mantle — its controller may have it deal damage equal to its power plus 2 to another target creature"

// farrelsMantleTarget is "another target creature": any creature but the
// one the Aura enchants.
func farrelsMantleTarget(_ game.TriggerContext, source *game.Card, _ *game.Game) *game.TargetSpec {
	host := source.AttachedTo.ID
	return &game.TargetSpec{
		Mode: "creature", Label: "another target creature",
		Zones: []game.ZoneKind{game.ZoneBattlefield},
		CardOK: func(_ *game.Game, _ uuid.UUID, c game.Card, _ game.ZoneKind) bool {
			return c.IsCreature() && c.InstanceID != host
		},
		Min: 1, Max: 1,
	}
}

// farrelsMantleAnswer is the "yes": the enchanted creature (the first
// carried ID) deals damage equal to its power plus 2 to the target (the
// second), then assigns no combat damage this turn. Keyed (#4291).
var farrelsMantleAnswer = effects.MayYes("confirm/farrels-mantle-damage", func(ctx *effects.Context, r game.ConfirmAnswer) error {
	host, target := effects.CarryAt(r, 0), effects.CarryAt(r, 1)
	amount := effects.B31CurrentPowerOf(ctx.Game, host) + 2
	if err := (effects.DealDamage{Source: host, Target: target, Amount: amount}).Apply(ctx); err != nil {
		return err
	}
	effects.EnchantedAssignsNoCombatDamage(ctx, host, "Farrel's Mantle — assigns no combat damage this turn")
	return nil
})
