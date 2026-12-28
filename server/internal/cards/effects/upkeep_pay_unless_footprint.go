package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// upkeep_pay_unless_footprint.go — "sacrifice <this permanent> unless you
// pay <mana>" as a declared step (trig118, #9282): Nicol Bolas, Haazda
// Shield Mate, Stasis and every other row written as
// UpkeepPayUnless{Cost, Else: UpkeepSacrificeSource}.
//
// It is MayPay's declaration (#8508, may_pay.go) with the consequence on
// the other answer: the controller decides as the item resolves whether to
// pay a fixed mana cost, and the item may then sacrifice its own source.
// Both halves are declared as if they happened, as every step is: the
// payment's mana (FootprintMayPayMana, which also makes the item one its
// controller decides) and the source's sacrifice (FootprintSacrificeSource,
// CR 701.21a).
//
// Only that shape: the controller's own payment of mana alone, the shared
// sacrifice for its decline, and nothing carried. A payment that isn't
// mana (Barrow Ghoul's exile, Season of the Witch's life), mana paid with
// life too (Infernal Darkness), a cumulative upkeep's spend purpose, another
// chooser (Rhystic Study's shape) or any other decline (damage, phasing,
// losing the game) is still undescribed and keeps its prompt.
func (p UpkeepPayUnless) footprints() ([]game.FootprintStep, bool) {
	if p.Chooser != uuid.Nil || p.Cost == "" || p.Action != nil || p.LifeCost != 0 || p.SpendPurpose != "" ||
		len(p.Carry) > 0 || p.Else.Key() != UpkeepSacrificeSource.Key() {
		return nil, false
	}
	return []game.FootprintStep{{Kind: game.FootprintMayPayMana, ManaCost: p.Cost}, {Kind: game.FootprintSacrificeSource}}, true
}
