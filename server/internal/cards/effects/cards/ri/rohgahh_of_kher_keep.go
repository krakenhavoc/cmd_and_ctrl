package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Rohgahh of Kher Keep — Legendary Creature — Kobold {2}{B}{B}{R}{R}, 5/5
// (Legends, S82 OLD batch 871):
//
//	"At the beginning of your upkeep, you may pay {R}{R}{R}. If you don't, tap
//	 Rohgahh and all creatures named Kobolds of Kher Keep, then an opponent gains
//	 control of them.
//	 Creatures you control named Kobolds of Kher Keep get +2/+2."
//
// The upkeep trigger is Rohgahh's controller's: a may-pay whose decline branch
// taps Rohgahh and every creature named Kobolds of Kher Keep (whoever controls it),
// then asks the controller which opponent gains control of them, with no end
// (CR 611.2a). The pump is a layer 7c static on the controller's creatures with
// that name.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "44412804-aa69-4e62-b118-123741d91914",
		Name:         "Rohgahh of Kher Keep",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.OldB871PumpYourNamed("Kobolds of Kher Keep", 2, 2, "Creatures you control named Kobolds of Kher Keep get +2/+2."),
		},
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Rohgahh of Kher Keep — pay {R}{R}{R} or tap them and an opponent gains control of them", effects.OldB871RohgahhUpkeepOffer),
		},
	})
}
