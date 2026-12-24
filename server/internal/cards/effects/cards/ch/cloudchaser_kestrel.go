package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Cloudchaser Kestrel — Creature — Bird {1}{W}{W}, 2/2 (Time Spiral, S82 OLD
// gap batch d094, #5596):
//
//	"Flying
//	 When this creature enters, destroy target enchantment.
//	 {W}: Target permanent becomes white until end of turn."
//
// Cloudchaser Eagle's enters trigger (mandatory, with no enchantment it has no
// target and is removed, CR 603.3d) and a targeted layer-5 colour change to
// white until end of turn, set rather than added (CR 105.3), judged again as
// the ability resolves (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "4771f50c-0844-4d3a-90ea-406d65ebccfa",
		Name:            "Cloudchaser Kestrel",
		Completeness:    effects.CompletenessFull,
		Purpose:         game.Purpose{EntersDestroys: "enchantment"}, // #7716
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.WhenThisEnters("Cloudchaser Kestrel — destroy target enchantment", effects.DestroyChosenPermanent),
				effects.TargetPermanent("target enchantment", effects.Enchantment())),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{W}: Target permanent becomes white until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerProtect},
			Cost:    effects.ManaCost("{W}"),
			Targets: effects.TargetPermanent("target permanent"),
			Effect:  effects.OldD094TargetBecomesWhiteUntilEndOfTurn("Cloudchaser Kestrel"),
		}},
	})
}
