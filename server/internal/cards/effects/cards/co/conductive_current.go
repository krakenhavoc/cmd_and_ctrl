package cardsco

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Conductive Current — Sorcery {R}{R}{R} (Alchemy: Midnight Hunt, S82 GAP11
// k003, seam S11-03, #6479):
//
//	"Conductive Current deals 3 damage to each creature. Choose an instant or
//	 sorcery card in your hand. It perpetually gains "If this spell would deal
//	 noncombat damage to a permanent or player, it deals that much damage plus
//	 2 instead.""
//
// The sweep is Slagstorm's first mode. The pick is a choice, not a target, and
// stays hidden (Sap Vitality's). The gained ability is a bundle this card
// registers, carried perpetually by the chosen card (S7-04): a replacement
// effect of the card that functions while it is a spell (CR 113.6, CR 614.1),
// which the replacement pipeline gathers from a spell's perpetual grants
// (game/perpetual_spell_replacements.go, S11-03). Two grants on one card are
// two replacements, each adding 2.
//
// No simplification.
const conductiveCurrentGrant = "conductive-current/plus-two"

func init() {
	choose := effects.Gap7ChooseInHand("choose-cards/gap11-k003-conductive-current-grant",
		"Conductive Current — choose an instant or sorcery card in your hand; it perpetually gains \"If this spell would deal noncombat damage to a permanent or player, it deals that much damage plus 2 instead\"",
		func(c game.Card) bool { return c.IsInstant() || c.IsSorcery() },
		effects.Gap7PerpetualMods("Conductive Current", game.GrantAbilitiesMod(conductiveCurrentGrant)))
	effects.Register(effects.Spec{
		OracleID:     "e99b0bf8-054a-4fa6-ad67-58ccb7cba004",
		Name:         "Conductive Current",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDamage, Amount: 3}},
		Grants: []effects.AbilityGrant{{
			Key: conductiveCurrentGrant,
			Replacements: []game.ReplacementEffect{{
				Watches: []game.EventKind{game.EventDealDamage},
				AppliesTo: func(ev *game.ReplacementEvent, _ *game.Game, src *game.Card) bool {
					return src != nil && ev.Kind == game.RepEventDamage && !ev.IsCombatDamage &&
						ev.DamageAmount > 0 && ev.DamageTarget != uuid.Nil && ev.DamageSource == src.InstanceID
				},
				Commutes: game.CommuteDamageAdd,
				Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
					ev.DamageAmount += 2
					return nil
				},
				Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
					return src.Controller
				},
				Label: "This spell deals that much damage plus 2 instead",
			}},
			Text: "If this spell would deal noncombat damage to a permanent or player, it deals that much damage plus 2 instead.",
		}},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if err := effects.DamageEachMatching(ctx, effects.Creature(), 3); err != nil {
				return err
			}
			return choose(ctx.Game, item)
		},
	})
}
