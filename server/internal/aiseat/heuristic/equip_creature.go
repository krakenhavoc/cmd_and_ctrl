package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// equip_creature.go: #3615 judged37. An opponent's Karn animated the
// bot's Skullclamp into a 1/1, and with an empty hand the bot spent its
// mana equipping it onto Ledger Shredder, three times that turn and
// again in the sampled window (judged-101c2ead-1851-s3): each equip
// resolved, and the Skullclamp fell off at once. CR 301.5c: an
// Equipment that's also a creature can't equip a creature unless it
// has reconfigure; the engine unattaches it as a state-based action
// (CR 704.5n, game/attach.go). Every equip of it then buys nothing,
// and the flat activation price made it beat passing for ever.

// equipsAsCreature reports whether this activation of src is an equip
// (not a reconfigure) while src is itself a creature and has no
// reconfigure row, so the attach cannot stay.
func equipsAsCreature(src *protocol.CardView, cp activateParams) bool {
	row := rowAt(src, cp.AbilityIndex)
	if row == nil || !row.Equip || row.Reconfigure || !isCreature(src) {
		return false
	}
	for i := range src.ActivatedAbilities {
		if src.ActivatedAbilities[i].Reconfigure {
			return false
		}
	}
	return true
}
