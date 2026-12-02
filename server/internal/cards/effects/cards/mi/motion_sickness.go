package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Motion Sickness — Enchantment — Aura {3}{U} (Unfinity):
//
//	"Enchant creature
//	 When this Aura enters, tap enchanted creature.
//	 Enchanted creature doesn't untap during its controller's untap step.
//	 Whenever you visit an Attraction, you may attach this Aura to target
//	 tapped creature."
//
// Claustrophobia's lock (the entry tap and the untap restriction) and a
// "whenever you visit" trigger (EventVisitAttraction, one per visited
// Attraction, for its controller's visits only). The trigger is a CR
// 603.5 "you may" asked as it resolves; its target is any tapped creature
// (an Aura may be moved to a creature an opponent controls, CR 303.4f), and
// the attach is the engine's, which refuses an Aura that has left the
// battlefield or could not enchant the creature (CR 701.3b, 303.4d).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:              "d0bb7a44-f93b-4acb-b69f-81efe0a3ae2d",
		Name:                  "Motion Sickness",
		Completeness:          effects.CompletenessFull,
		Targets:               effects.EnchantCreature(),
		Purpose:               game.Purpose{Aura: game.AuraHarm},
		UntapStepRestrictions: []game.UntapStepRestriction{effects.EnchantedDoesntUntap()},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Motion Sickness — tap enchanted creature", effects.TapEnchantedCreatureOnEntry),
			effects.Optional(effects.Targeting(
				effects.On(game.EventVisitAttraction, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
					return ev.Actor == source.Controller
				}, "Motion Sickness — attach this Aura to target tapped creature", effects.AttachSourceToTarget),
				effects.TargetCreature("target tapped creature", effects.TappedPermanent()),
			), "Motion Sickness — attach this Aura to target tapped creature?"),
		},
	})
}
