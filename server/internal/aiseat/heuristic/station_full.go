package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// station_full.go is #7819's Config.StationStopsWhenFull (judged57, seed
// 7970100, round 9): station's only payoff on the move is
// stationPowerPayoff per point of the tapped creature's power (#759),
// whatever the Spacecraft already has. Exploration Broodship at 11
// charge counters, past its highest station number 8, tapped Evercoat
// Ursine before combat at +0.50: the counters unlock nothing more. The
// view's StationMax (game.HighestStationNumber) says where the last
// threshold is; at or past it the payoff is gone and only the tap's
// cost is left.

// stationFull reports whether src's charge counters already reach its
// highest station number, with the switch on.
func (p *Policy) stationFull(src *protocol.CardView) bool {
	if !p.cfg.StationStopsWhenFull || src == nil || src.StationMax <= 0 {
		return false
	}
	return src.Counters["charge"] >= src.StationMax
}
