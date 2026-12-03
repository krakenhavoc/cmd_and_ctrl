package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Wyll of the Fey Pact — Legendary Creature — Human Warlock {3}{R}{R}{G}, 5/5
// (Alchemy Horizons: Baldur's Gate, S82 GAP7 f143, #6479), a specialized
// Wyll, Pact-Bound Duelist (S7-07):
//
//	"When this creature specializes, you may sacrifice another creature or an
//	 artifact. If you do, Wyll of the Fey Pact perpetually gets +3/+3 and gains
//	 trample."
//
// Both changes are perpetual (S7-04), on the card itself while it is still the object
// that specialized: +3/+3 as a perpetual modification, trample as a perpetual keyword.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "bd276f47-63a1-49e8-9f6e-ed88ef3b9c45",
		Name:         "Wyll of the Fey Pact",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisSpecializes("Wyll of the Fey Pact — you may sacrifice another creature or an artifact; if you do, it perpetually gets +3/+3 and gains trample",
				effects.WyllMaySacrificeAnother("Wyll of the Fey Pact — sacrifice another creature or an artifact? If you do, Wyll perpetually gets +3/+3 and gains trample", effects.WyllFeySacrificed)),
		},
	})
}
