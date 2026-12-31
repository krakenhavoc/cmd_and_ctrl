package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// return_removes_attacker.go is #10429: a pick whose declared entry is
// only what its controller gets back for the removal (Swords to
// Plowshares' life equal to the power, Path to Exile's and Assassin's
// Trophy's basic land) takes an attacker out of combat.
//
// removedAttackers (attacker_save.go) read a pick as removed when
// killedPicks saw a death or takesFromCombat an Exiles / PhasesOut entry.
// Swords and Path declare their exile on the card (RemovesByExile), and
// their target entry is the return alone, which entryKills rightly reads
// as an exile, no death (CR 700.4). So neither check fired, and the
// lethal-save credit (#7089) and the big-hit credit (#10348) were 0 for
// both. look52's seed 520004104 (round 11, seq 2292): atraxa-superfriends
// on 12 life, one 2/2 Spirit untapped and Swords in hand, attacked by
// Omnath, Locus of Rage and three 5/5 Elementals for 20, priced Swords at
// Omnath at −10.27 (the 5 life it gives jund, on 1, at −21.76, and no
// save), held it, chumped and died at −3. The kill leaves 10 after the
// chump.

// returnRemoves reports whether a pick with entry e, cast from source,
// removes opposing creature c: e declares nothing but a removal's
// return (RemovalReturning with life equal to power or lands), and the
// card exiles the pick or, destroying it, c isn't indestructible
// (CR 702.12b).
func returnRemoves(e *protocol.TargetPurposeView, c, source *protocol.CardView) bool {
	if e == nil || e.Damage > 0 || e.Pump != nil || e.UntilEndOfTurn != "" || e.Lasting != "" ||
		e.Reanimates || e.Returns == nil || !(e.Returns.LifeEqualToPower || e.Returns.Lands > 0) {
		return false
	}
	if source != nil && source.Purpose != nil && source.Purpose.RemovesByExile {
		return true
	}
	return c != nil && !hasKeyword(c, "indestructible")
}
