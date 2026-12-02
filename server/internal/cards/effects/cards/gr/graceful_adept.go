package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Graceful Adept — Creature — Human Wizard {2}{U}, 1/3 (Champions of
// Kamigawa, #5603):
//
//	"You have no maximum hand size."
//
// The Spec's NoMaxHandSize flag (Body of Knowledge's static), read in the
// cleanup step (CR 402.2, CR 514.1) while the Adept is on the battlefield.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:      "684b2026-1589-4f59-bd72-5795fae44c1c",
		Name:          "Graceful Adept",
		Completeness:  effects.CompletenessFull,
		NoMaxHandSize: true,
	})
}
