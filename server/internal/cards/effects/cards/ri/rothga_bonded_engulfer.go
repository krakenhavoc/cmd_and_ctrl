package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Rothga, Bonded Engulfer — Legendary Creature — Phyrexian Beast {2}{G}{G},
// 4/4 (Alchemy: Phyrexia, S82 GAP7 f128, #6479):
//
//	"Trample
//	 When Rothga, Bonded Engulfer enters, you get a one-time boon with 'When
//	 you cast a creature spell, it perpetually gets +X/+X, where X is its
//	 power.'"
//
// The boon is EmblemSpec{Boon: true} (ADR 0099 amendment 2026-11-24): its
// trigger triggers once and the boon is gone. X is the creature spell's power
// as the trigger resolves, and the change goes on only while it is still that
// spell (CR 400.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "fc10aaa0-8a2c-4ffb-9bdd-0a518616a59a",
		Name:            "Rothga, Bonded Engulfer",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"trample"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Rothga, Bonded Engulfer — you get a one-time boon", effects.Do(effects.CreateEmblem{})),
		},
		Emblem: &effects.EmblemSpec{
			Label:     "Rothga, Bonded Engulfer boon",
			Text:      "When you cast a creature spell, it perpetually gets +X/+X, where X is its power.",
			Boon:      true,
			Triggered: []game.TriggeredAbility{effects.Gap7F128RothgaBoon("Rothga boon — that creature perpetually gets +X/+X, where X is its power")},
		},
	})
}
