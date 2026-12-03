package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Flaming Fist Duskguard — Creature — Dwarf Soldier {1}{W}, 3/1 (Alchemy:
// Baldur's Gate, S82 GAP7 f113, #6479):
//
//	"When Flaming Fist Duskguard enters the battlefield, you get a boon
//	 with "When you cast your next creature spell, it perpetually gets
//	 +1/+0.""
//
// A boon (EmblemSpec{Boon: true}) with one trigger: your next creature
// spell's card perpetually gets +1/+0 (S7-04), and the boon is gone as it
// triggers (Valiant Farewell's boon with +1/+0).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d32ada85-3234-424d-8502-8a90521a3361",
		Name:         "Flaming Fist Duskguard",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Flaming Fist Duskguard — you get a boon", effects.Do(effects.CreateEmblem{})),
		},
		Emblem: &effects.EmblemSpec{
			Label: "Flaming Fist Duskguard boon",
			Text:  "When you cast your next creature spell, it perpetually gets +1/+0.",
			Boon:  true,
			Triggered: []game.TriggeredAbility{
				effects.BoonCreatureSpellPerpetualPT("Flaming Fist Duskguard boon — that creature perpetually gets +1/+0", 1, 0, false),
			},
		},
	})
}
