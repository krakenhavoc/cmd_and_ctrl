package cardso

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const opalineSliverGrant = "opaline-sliver/draw"

// Opaline Sliver — Creature — Sliver {1}{W}{U}, 2/2 (Secret Lair Drop):
//
//	"All Slivers have "Whenever this permanent becomes the target of a spell an
//	 opponent controls, you may draw a card.""
//
// A granted triggered ability on every Sliver (ADR 0093; the host is the source, its
// controller "you"). EventBecomesTarget fires once per target slot as the targets are
// chosen, so the trigger resolves before the spell does; only a SPELL counts (not an
// ability), controlled by an opponent of the Sliver's controller (SelfTargetedByASpell
// with the controller test). The draw is the Sliver controller's own "may".
//
// No simplification.
func init() {
	t := effects.On(game.EventBecomesTarget, func(ev game.Event, source *game.Card, c game.Characteristic, g *game.Game) bool {
		return effects.SelfTargetedByASpell(ev, source, c, g) && ev.Actor != uuid.Nil && ev.Actor != source.Controller
	}, "Opaline Sliver — you may draw a card", effects.Do(effects.DrawCards{N: 1}))
	t.OptionalPrompt = &game.TriggerOptionalPrompt{Question: "Opaline Sliver — draw a card?"}
	effects.Register(effects.Spec{
		OracleID:     "a871b03e-0218-4c15-8ad8-c8284b5be45f",
		Name:         "Opaline Sliver",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key:       opalineSliverGrant,
			Triggered: []game.TriggeredAbility{t},
			Text:      "Whenever this permanent becomes the target of a spell an opponent controls, you may draw a card.",
		}},
		Static: []game.StaticAbility{
			effects.TribalAbilityGrant(effects.TribeFilter{Tribes: []string{"Sliver"}}, opalineSliverGrant),
		},
	})
}
