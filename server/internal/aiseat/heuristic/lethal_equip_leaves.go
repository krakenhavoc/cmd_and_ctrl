package heuristic

import (
	"maps"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// lethal_equip_leaves.go is Config.KillEquipMoveUnhastes (#10434).
//
// Seed 26123605, round 11: jund-landfall had Lightning Greaves on an
// Elemental token that entered that turn, and Tireless Provisioner, cast
// that turn too. The kill search (lethal_equip_haste.go, #7736) offered
// "equip Greaves onto the Provisioner" as a piece that hastes the
// Provisioner, and still counted the Elemental in the attack, hasted by
// the Greaves it was about to lose. So the line claimed a kill, the
// equip resolved, and in the next window the reverse move claimed the
// same kill: 27 equips in one main phase, until the loop detector
// (ADR 0253) stopped it.
//
// An equip attaches the Equipment to its new host (CR 702.6a), so the
// host it leaves is no longer the equipped creature, and a creature
// that has not been under its controller's control since the turn
// began can not attack without haste (CR 302.6, CR 702.10b). With the
// switch on, an equip piece that moves a haste Equipment off one of the
// bot's creatures that entered this turn names that creature, and the
// line's attack leaves it home, as it leaves home the creatures the
// line's mana taps. A host that has been there since the turn began
// keeps attacking, as before. Entry is read from the log as
// haste_equip_move.go reads it (enteredThisTurn), and a token's creation
// too (tokenMadeThisTurn), so a creature with
// haste of its own that entered this turn is left home too: never more
// attack than the board gives.

// equipLeavesSick is the instance ID of src's current host when moving
// src onto newHost leaves that host unable to attack, or "".
func (st *state) equipLeavesSick(src, newHost *protocol.CardView) string {
	old := st.attach.hostOf(src)
	if old == nil || old.Controller != st.me || !isCreature(old) || old.InstanceID == newHost.InstanceID {
		return ""
	}
	if !st.enteredThisTurn(old.InstanceID) && !st.tokenMadeThisTurn(old.InstanceID) {
		return ""
	}
	return old.InstanceID
}

// tokenMadeThisTurn reports whether the log shows the token with this
// instance ID created this turn. A token's creation is a "token" event,
// not a zone change, so enteredThisTurn does not see it: the Elemental
// Omnath, Locus of Rage made in #10434's turn.
func (st *state) tokenMadeThisTurn(id string) bool {
	if st.view == nil || id == "" {
		return false
	}
	turn := st.view.Turn.Seq
	for i := len(st.view.Log) - 1; i >= 0; i-- {
		e := &st.view.Log[i]
		if e.Turn != 0 && e.Turn < turn {
			break
		}
		if e.Turn == turn && e.CardID == id && e.Kind == protocol.LogToken {
			return true
		}
	}
	return false
}

// lineUnhasted is tapped with every creature line's equips leave sick
// added, a copy when it adds any. A creature a piece of the line names
// as the host of a haste is not left out.
func lineUnhasted(line []*killPiece, tapped map[string]bool) map[string]bool {
	var out map[string]bool
	for _, k := range line {
		id := k.hasteLeaves
		if id == "" || tapped[id] || out[id] {
			continue
		}
		hasted := false
		for _, o := range line {
			hasted = hasted || o.hasteHost == id
		}
		if hasted {
			continue
		}
		if out == nil {
			out = maps.Clone(tapped)
			if out == nil {
				out = map[string]bool{}
			}
		}
		out[id] = true
	}
	if out == nil {
		return tapped
	}
	return out
}
