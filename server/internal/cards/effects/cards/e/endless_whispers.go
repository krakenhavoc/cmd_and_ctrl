package cardse

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Endless Whispers — Enchantment {2}{B}{B} (Fifth Dawn, #5604):
//
//	"Each creature has 'When this creature dies, choose target opponent. That
//	 player puts this card from its owner's graveyard onto the battlefield
//	 under their control at the beginning of the next end step.'"
//
// The grant is Vile Consumption's (every creature, any player's). The dies
// trigger targets an opponent of the creature's controller and schedules a
// delayed trigger controlled by that opponent, so the card enters under their
// control (Rescue from the Underworld's body): only if it is still the same
// object in the graveyard (CR 603.7c, 400.7), and never a token.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "47630b28-c0bc-4911-8d76-33c6fcabf2d7",
		Name:         "Endless Whispers",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: endlessWhispersGrant,
			Triggered: []game.TriggeredAbility{
				effects.Targeting(
					effects.WhenThisDies("Endless Whispers — target opponent puts this card onto the battlefield under their control at the beginning of the next end step", endlessWhispersDies),
					effects.TargetPlayer("target opponent", effects.Opponent())),
			},
			Text: "When this creature dies, choose target opponent. That player puts this card from its owner's graveyard onto the battlefield under their control at the beginning of the next end step.",
		}},
		Static: []game.StaticAbility{
			effects.TribalAbilityGrant(effects.TribeFilter{}, endlessWhispersGrant),
		},
	})
}

const endlessWhispersGrant = "endless-whispers/dies-opponent-steals"

func endlessWhispersDies(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	var opponent uuid.UUID
	for _, t := range ctx.LegalTargets() {
		if t.Kind == game.TargetPlayer {
			opponent = t.ID
		}
	}
	c, ok := g.LookupCardForEffect(item.SourceCardID)
	if opponent == uuid.Nil || !ok || c.IsToken() {
		return nil
	}
	if z := g.FindCardZoneForEffect(item.SourceCardID); z == nil || z.Kind != game.ZoneGraveyard {
		return nil
	}
	return effects.ScheduleDelayedTrigger{
		Controller: opponent,
		Label:      "Endless Whispers — put " + c.Name + " onto the battlefield under your control",
		Cards:      []uuid.UUID{item.SourceCardID},
		Body:       effects.ReturnTheObjectsTogetherUnderYourControlBody,
		Params:     game.EffectParams{Objects: []game.ObjectRef{{ID: item.SourceCardID, Epoch: c.ObjectEpoch}}},
	}.Apply(ctx)
}
