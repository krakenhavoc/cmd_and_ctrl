package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// My Laughter Echoes — Ongoing Scheme (Duskmourn Commander, GAP7 batch
// f216, seams S7-19 and S7-23, #6479):
//
//	"(An ongoing scheme remains face up until it's abandoned.)
//	 Whenever you set a non-ongoing scheme in motion, you may abandon this
//	 scheme. If you do, set that scheme in motion again."
//
// The trigger watches EventSetInMotion for a non-ongoing scheme of its
// controller's. That scheme is still face up as the trigger resolves: a
// non-ongoing scheme waits in the command zone while any scheme's
// triggered ability is on the stack (CR 314.6). "You may" is asked as it
// resolves (CR 603.5); abandoning works only while this scheme is still
// face up (CR 701.33a), and then the scheme is set in motion again where
// it is (CR 701.32b), so its own "when you set this scheme in motion"
// triggers a second time. A face-down My Laughter Echoes triggers on
// nothing, so it cannot loop.
//
// No simplification.
func init() {
	const name = "My Laughter Echoes"
	effects.Register(effects.Spec{
		OracleID:     "c8653411-318b-41a9-8a74-f8b2ddd77892",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{{
			Watches: []game.EventKind{game.EventSetInMotion},
			Key:     name + " — you may abandon this scheme; if you do, set that scheme in motion again",
			AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return ev.Actor == source.Controller && ev.CardID != source.InstanceID &&
					!g.SchemeIsOngoingForEffect(ev.CardID)
			},
			OptionalPrompt: &game.TriggerOptionalPrompt{Question: name + " — abandon this scheme to set that scheme in motion again?"},
			Effect: func(g *game.Game, item *game.StackItem) error {
				if item.Trigger == nil || !effects.AbandonThisScheme(g, item) {
					return nil
				}
				g.SetThatSchemeInMotionAgainForEffect(item.Controller, item.Trigger.Event.CardID)
				return nil
			},
		}},
	})
}
