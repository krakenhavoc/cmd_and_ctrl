package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Reflective Rimekin — Creature — Elemental Wizard {2}{U}, 3/2 (Alchemy:
// Edge of Eternities, S82 GAP7 f095, #6479):
//
//	"When this creature enters, you get a one-time boon with "When you cast
//	 an instant or sorcery spell with mana value 3 or less, copy it. You may
//	 choose new targets for the copy.""
//
// The boon's one trigger watches your instant and sorcery casts with mana
// value 3 or less (read off the spell as it is cast) and copies the spell as
// Double Vision's does (CR 707.10c); it is gone once it has triggered.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6e924ac1-c9f1-4fd1-8c44-a933b82151fd",
		Name:         "Reflective Rimekin",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Reflective Rimekin — you get a one-time boon", effects.Do(effects.CreateEmblem{})),
		},
		Emblem: &effects.EmblemSpec{
			Label: "Reflective Rimekin boon",
			Text:  "When you cast an instant or sorcery spell with mana value 3 or less, copy it. You may choose new targets for the copy.",
			Boon:  true,
			Triggered: []game.TriggeredAbility{
				effects.On(game.EventCast, effects.YouCast(effects.And(effects.Or(effects.Instant(), effects.Sorcery()), effects.ManaValueLE(3))),
					"Reflective Rimekin boon — copy that spell; you may choose new targets for the copy", effects.CopyTheTriggeringSpellWithNewTargets),
			},
		},
	})
}
