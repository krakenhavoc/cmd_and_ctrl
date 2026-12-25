package heuristic

import (
	"encoding/json"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// idle_restrict.go is Config.IdleRestrictRows (#8010, judged66): "target
// creature can't attack or block this turn" does nothing once this turn's
// blockers are declared (CR 509.1: blocks are declared as the step
// begins, before any player gets priority).
//
// Endbringer's "{C}, {T}: Target creature can't attack or block this turn"
// declares a harm until end of turn with no amount and the restrict answer
// (effects.HarmUntilEOT(0, 0, 0) beside game.AnswerRestrict).
// temporaryHarmValue reads a harm with no amount as removal, so the row
// was worth a pick removed (+10.56 on a Pyrogoyf) in every window,
// including the bot's own end step. Config.TapUntapsOnOthersTurns stopped
// charging Endbringer's tap as a lost blocker, and the bot then spent the
// row at its own end step, where it changes nothing, over its draw and
// its ping.
//
// With the switch on, a row whose whole purpose is that restriction is
// priced as valueInResponse (below passing) from this turn's declare
// blockers step on, on any player's turn.

// idleRestrictRow reports whether row declares only a "can't attack or
// block this turn" restriction and this turn's blocks are declared.
func (st *state) idleRestrictRow(row *protocol.ActivatedAbilityView) bool {
	if row == nil || !(blocksDeclaredStep(st.step) || combatOverStep(st.step)) {
		return false
	}
	pv := row.Purpose
	if pv == nil || pv.Answers == nil || len(*pv.Answers) != 1 || (*pv.Answers)[0] != "restrict" || pv.Targets == nil || len(*pv.Targets) == 0 {
		return false
	}
	rest := *pv
	rest.Targets, rest.Answers = nil, nil
	if rest.Priced() {
		return false
	}
	bare, _ := json.Marshal(protocol.TargetPurposeView{UntilEndOfTurn: targetHarm})
	for _, e := range *pv.Targets {
		e.Slot = 0
		got, err := json.Marshal(e)
		if err != nil || string(got) != string(bare) {
			return false
		}
	}
	return true
}
