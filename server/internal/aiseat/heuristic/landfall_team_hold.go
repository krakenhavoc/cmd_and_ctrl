package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// landfall_team_hold.go is #10381's Config.ReleaseBeforeLandfallTeam:
// held removal at a landfall payoff that grows its controller's board is
// cast before the land comes.
//
// #6596's hold keeps instant removal for the end step before the bot's
// untap, or for the pick's attack. In seed 16120003 (round 13, seq 2669)
// Vat of Rebirth returned Avenger of Zendikar in golgari-reanimator's
// precombat main. dsc-endless-punishment, on 5 life with Terminate up,
// passed "hold for an opponent's turn" with the enter trigger on the
// stack. Then Path of Ancestry came down and put a +1/+1 counter on each
// of 20 Plants, which killed seat 3 that combat. #8065's outgrow release
// (outgrow_hold.go) reads only the pick's own growth; this reads the
// growth a land gives the rest of the board.
//
// The hold lets go when the pick has a landfall row that makes tokens or
// puts counters on its controller's team, and the land is still to come:
// its controller is the active player, short of its end step, with a
// land drop left this turn (the window landfallGrowthAhead reads). Killing the payoff then loses its controller every
// later landfall, starting with this turn's. A land already played, or a
// payoff whose landfall grows nothing but itself, keeps the hold.

// landfallTeamAhead reports whether bc's controller is about to grow its
// board through bc's landfall this turn.
func (st *state) landfallTeamAhead(cfg Config, bc *protocol.CardView) bool {
	if !cfg.ReleaseBeforeLandfallTeam || bc == nil || bc.Controller == st.me || st.myTurn {
		return false
	}
	if !growsTeamOnLandfall(cfg, bc) {
		return false
	}
	if st.activeID() != bc.Controller {
		return false
	}
	switch st.step {
	case "end", "cleanup":
		return false
	}
	seat := st.seatByID(bc.Controller)
	return seat != nil && seat.LandsPlayedThisTurn < seat.LandDropsPerTurn
}

// growsTeamOnLandfall reports whether bc has a landfall row that makes
// tokens or puts +1/+1 counters on its controller's creatures.
func growsTeamOnLandfall(cfg Config, bc *protocol.CardView) bool {
	for _, r := range bc.AbilityRows {
		if r.Kind != "triggered" || r.Purpose == nil || !landfallRowRead(cfg, r.Purpose.LandfallPayoff) {
			continue
		}
		if l := r.Purpose.LandfallPayoff; l.TeamCounters > 0 || l.Tokens > 0 {
			return true
		}
	}
	return false
}
