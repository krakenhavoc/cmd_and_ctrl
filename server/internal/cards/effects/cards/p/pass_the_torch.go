package cardsp

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Pass the Torch — Instant {1}{R} (Alchemy: Streets of New Capenna, S82 GAP7
// f129, #6479):
//
//	"Pass the Torch deals 2 damage to any target. Choose a creature card in
//	 your hand. It perpetually gains 'Whenever this creature deals combat
//	 damage to a player, you may cast target card named Pass the Torch from
//	 your graveyard without paying its mana cost. If you do, this creature
//	 perpetually loses this ability.'"
//
// The gained ability is a bundle this card registers (ADR 0093), granted
// perpetually (S7-04): once the creature is a permanent it is its own
// triggered ability, "you may" (the optional prompt as it resolves) over a
// target card named Pass the Torch in the controller's graveyard, re-checked
// as it resolves. The free cast is a "{0}" permission offered during the
// resolution (CR 608.2g); only when the spell really is cast does the
// follow-up take the grant off the creature's record (PerpetuallyRemove...),
// so declining keeps the ability.
//
// No simplification.
func init() {
	const key = "pass-the-torch/recast"
	pick := effects.Gap7ChooseInHand("choose-cards/pass-the-torch-grant",
		"Pass the Torch — choose a creature card in your hand; it perpetually gains the ability to recast Pass the Torch",
		effects.Gap7CreatureCard, effects.Gap7PerpetualMods("Pass the Torch", game.GrantAbilitiesMod(key)))
	loseIt := game.RegisterCastFollowUp("pass-the-torch/lose-the-ability", func(g *game.Game, f game.CastFollowUp) error {
		if f.Object.ID != uuid.Nil {
			g.PerpetuallyRemoveGrantForEffect(f.Object.ID, key)
		}
		return nil
	})
	recast := effects.WheneverThisDealsCombatDamageToAPlayer("This creature — you may cast target card named Pass the Torch from your graveyard without paying its mana cost; if you do, this creature perpetually loses this ability",
		func(g *game.Game, item *game.StackItem) error {
			ctx := effects.NewContext(g, item)
			t, ok := effects.FirstLegalTarget(ctx)
			if !ok || t.Kind != game.TargetCard {
				return nil
			}
			c, found := g.LookupCardForEffect(t.ID)
			if !found {
				return nil
			}
			obj := game.ObjectRef{ID: item.SourceCardID, Epoch: g.ObjectEpochForEffect(item.SourceCardID)}
			g.GrantCastPermissionToCardsForEffect(game.CastPermission{
				Player:         item.Controller,
				Zone:           game.ZoneGraveyard,
				Duration:       g.UntilEndOfTurnDuration(),
				Cost:           "{0}",
				Timing:         game.TimingFlash,
				CastOnly:       true,
				LapseOnPass:    game.LapseStaysInHand,
				FollowUp:       loseIt,
				FollowUpObject: &obj,
				Source:         item.SourceCardID,
				SourceName:     "Pass the Torch",
				Label:          "Pass the Torch — cast it without paying its mana cost",
			}, []game.Card{c})
			effects.OfferResolutionCastOver(g, item.Controller, item.SourceCardID, "Pass the Torch", game.MayCastKeywordFreeCast, effects.DeclineLeaveInGraveyard, t.ID)
			return nil
		})
	recast.Targets = effects.TargetCardInGraveyard("target card named Pass the Torch in your graveyard", effects.YouOwn(), effects.NamedCard("Pass the Torch"))
	recast.OptionalPrompt = &game.TriggerOptionalPrompt{Question: "Pass the Torch — cast target card named Pass the Torch from your graveyard without paying its mana cost?"}
	effects.Register(effects.Spec{
		OracleID:     "378fa12a-f3cd-4d28-9c27-8f2bf826a4f1",
		Name:         "Pass the Torch",
		Completeness: effects.CompletenessFull,
		Purpose:      effects.WithAnswers(effects.ForTargets(effects.DamageToTarget(0, 2)), game.AnswerRemove),
		Targets:      effects.TargetAny(),
		Grants: []effects.AbilityGrant{{
			Key:       key,
			Triggered: []game.TriggeredAbility{recast},
			Text:      "Whenever this creature deals combat damage to a player, you may cast target card named Pass the Torch from your graveyard without paying its mana cost. If you do, this creature perpetually loses this ability.",
		}},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if len(item.Targets) > 0 {
				if err := (effects.DealDamage{Source: ctx.Source(), Target: item.Targets[0].ID, Amount: 2}).Apply(ctx); err != nil {
					return err
				}
			}
			return pick(ctx.Game, item)
		},
	})
}
