package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// passer_holder_doom.go is data199's reading of removal at a permanent
// whose control passes each upkeep (Alexios, Deimos of Kosmos), under the
// existing Config.DoomReadsOwnPasser.
//
// data161 (salvage_pending.go) let stackHarmTo count the bot's own removal
// at an Alexios it holds, since the Alexios is not the bot's to keep. Two
// reads still missed it. Seed 19910303, round 8 (decision seqs 1306–1309):
// the seat holding the Alexios cast Resculpt at it (+14.08), then Stroke of
// Midnight above the Resculpt (+2.05: Stroke's 1/1 credited as the bot's
// return, and the mana-value proxy kept because the repeat read only
// opposing permanents), and the next seat cast Pongify at it above both
// (+6.97), because stackHarmTo skips an item whose controller holds its
// target unless the viewer is that holder. Pongify resolved first, and
// both Resculpt and Stroke were countered for no legal target.
//
// So an item of the holder's own at its passer is removal for every viewer,
// and the bot's own repeat at a passer it holds is waste (wasted_targets.go,
// own_spell_pick.go) with no return credited (net_removal.go).

// holderPasses reports whether permanent c passes from its controller at
// the next upkeep: passesAway read from the controller's seat, for any
// viewer.
func (st *state) holderPasses(c *protocol.CardView) bool {
	if c == nil || c.Unimplemented || c.Purpose == nil || !c.Purpose.ControlPassesEachUpkeep || !st.passingControl {
		return false
	}
	return !st.passingSparesOwner || c.Owner != c.Controller
}
