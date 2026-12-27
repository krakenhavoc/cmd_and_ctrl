package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ayesha Tanaka — Legendary Creature — Human Artificer {W}{W}{U}{U}, 2/2
// (Legends, S82 OLD batch 883, #5639):
//
//	"Banding (Any creatures with banding, and up to one without, can attack in
//	 a band. Bands are blocked as a group. If any creatures with banding you
//	 control are blocking or being blocked by a creature, you divide that
//	 creature's combat damage, not its controller, among any of the creatures
//	 it's being blocked by or is blocking.)
//	 {T}: Counter target activated ability from an artifact source unless that
//	 ability's controller pays {W}. (Mana abilities can't be targeted.)"
//
// Banding is a printed keyword (CR 702.22). The tap ability is Brown Ouphe's
// target (an activated ability whose source is an artifact, read as the object
// it is or last was) with Counterspell-style tax: the ability's controller is
// asked for {W} as this resolves, and the ability is countered unless they pay.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "35e4ed0e-8ce2-4729-a009-0d6be8f47663",
		Name:            "Ayesha Tanaka",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"banding"},
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Counter target activated ability from an artifact source unless that ability's controller pays {W}.",
			Purpose: effects.ForTargets(effects.CountersTarget(0)),
			Cost:    effects.TapCost(),
			Targets: effects.TargetSpellOrAbility("target activated ability from an artifact source", effects.AnActivatedAbilityItem(), effects.OldB607FromAnArtifactSource()),
			Effect:  effects.OldB883CounterActivatedAbilityUnlessItsControllerPays("{W}", "Ayesha Tanaka"),
		}},
	})
}
