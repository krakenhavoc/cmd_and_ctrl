package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// phase_out_pick.go is Config.PricePhaseOutPicks (#8313): a choose_cards
// pick with the `phase_out` destination (game.ChoosePhaseOut), Ripples of
// Potential's and Change of Plans' "choose any number ... to phase out".
//
// The pick declared nothing before, so every answer had choose_cards' flat
// score and the first offered, "choose nothing", won. In bot136's seed
// 1362005 (turn 11) atraxa-superfriends cast Ripples in an opponent's
// declare-blockers step, priced as a combat shield, and phased out none of
// its planeswalkers, so Bloodghast took 2 loyalty off Tezzeret the Seeker.
//
// A permanent that phases out is treated as though it doesn't exist until
// its controller's next untap step (CR 702.26a, 702.26b). So a permanent of
// the bot's that an opponent threatens is worth phasing out: one an opposing
// creature is attacking, or one an opposing stack item targets. Any other
// costs a little in an opponent's turn (a blocker or an instant-speed source
// it no longer has) and a lot in the bot's own (the rest of its turn).

const (
	// choosePhaseOut is game.ChoosePhaseOut on the wire.
	choosePhaseOut = "phase_out"
	// phaseOutSaved is a threatened permanent phased out.
	phaseOutSaved = 1.0
	// phaseOutIdle is one nobody threatens, in an opponent's turn.
	phaseOutIdle = 0.25
	// phaseOutOwnTurn is one nobody threatens, in the bot's own turn.
	phaseOutOwnTurn = 1.0
)

// phaseOutPickValue prices one answer to a phase-out pick. False when the
// switch is off or the prompt is not one.
func (p *Policy) phaseOutPickValue(st *state, ch *protocol.PendingChoiceView, ids []string) (float64, bool) {
	if !p.cfg.PricePhaseOutPicks || ch == nil || ch.ChooseDestination != choosePhaseOut {
		return 0, false
	}
	threatened := st.threatenedByOpponents()
	var v float64
	for _, id := range ids {
		c := st.bf[id]
		switch {
		case c == nil || c.Controller != st.me:
			v -= phaseOutSaved
		case threatened[id]:
			v += phaseOutSaved
		case st.myTurn:
			v -= phaseOutOwnTurn
		default:
			v -= phaseOutIdle
		}
	}
	return v, true
}

// threatenedByOpponents is the permanents an opposing creature is attacking
// or an opposing stack item targets.
func (st *state) threatenedByOpponents() map[string]bool {
	out := map[string]bool{}
	for _, c := range st.bfCards() {
		if c.Controller != st.me && c.AttackingTarget != "" {
			out[c.AttackingTarget] = true
		}
	}
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.Controller == st.me {
			continue
		}
		for _, t := range it.Targets {
			out[t.ID] = true
		}
	}
	return out
}
