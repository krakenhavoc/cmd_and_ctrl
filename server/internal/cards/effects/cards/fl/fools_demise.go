package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Fool's Demise — Enchantment — Aura {4}{U} (Commander 2014, S82 gap batch
// c013, #5553):
//
//	"Enchant creature
//	 When enchanted creature dies, return that card to the battlefield under
//	 your control.
//	 When this Aura is put into a graveyard from the battlefield, return it to
//	 its owner's hand."
//
// Two triggers. The first is harvested while the Aura is still attached
// (Bequeathal's read) and returns the dead card as a new object (CR 400.7)
// under the Aura's controller; a card that has left the graveyard returns
// nothing. The second is Brilliant Halo's return of the Aura itself, however it
// reached the graveyard (the creature died, it was destroyed, or it fell off as
// a state-based action); both triggers fire together when the creature dies and
// the Aura goes with it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d719b761-a35d-4cec-b3fe-f0fc64278677",
		Name:         "Fool's Demise",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Triggered: []game.TriggeredAbility{
			effects.WhenEnchantedCreatureDies("Fool's Demise — return that card to the battlefield under your control", effects.Cmdr2B09ReturnTheEventCardUnderYourControl),
			effects.WhenThisDies("Fool's Demise — return it to its owner's hand", effects.ReturnThisCardFromYourGraveyardToHand),
		},
	})
}
