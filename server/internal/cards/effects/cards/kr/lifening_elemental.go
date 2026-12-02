package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Lifening Elemental — Creature — Vampire Elemental {5}{B}, 4/6 (Mystery
// Booster 2 playtest card, S82 gap batch d134, #5465):
//
//	"Lifelink
//	 Splice onto instant or sorcery {1}{B} (As you cast an instant or sorcery
//	 spell, you may reveal this card from your hand and pay its splice cost. If
//	 you do, add this card's abilities to that spell. It's still an instant or
//	 sorcery spell.)"
//
// Lifelink rides PrintedKeywords. The splice is the ordinary splice seam
// (ADR 0202): the card has no spell effect of its own, so splicing it adds no
// effect, but its Lifelink is one of the abilities CR 702.47a adds to the
// spell. A spell with lifelink gains its controller that much life for the
// damage it deals (CR 702.15d): game.SplicedText.Lifelink records it as the card
// is revealed and the damage tail reads it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "8ac13b2c-845e-4c49-9a8c-2cfcc69dc0d4",
		Name:            "Lifening Elemental",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"lifelink"},
		Splice:          effects.SpliceOntoInstantOrSorcery("{1}{B}"),
		// The registry wants a body for a spliced text; this card's abilities are
		// the keyword alone, which is no effect to run (the lifelink is read off
		// the spliced text, game.SplicedText.Lifelink).
		OnResolve: func(_ *game.StackItem, _ *effects.Context) error { return nil },
	})
}
