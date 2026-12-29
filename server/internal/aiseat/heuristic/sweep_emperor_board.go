package heuristic

// sweep_emperor_board.go is Config.SweepEmperorBoardOnce (#10064, bot317's
// Emperor audit, seed 15831101 round 9, seq 3412).
//
// sweepValueFor takes each swept permanent off its controller's Board and
// Strength and compares ScoreEval before and after. ScoreEval counts an
// emperor's whole strength EmperorWeight times (emperor.go, ADR 0250), so
// a wipe valued the other emperor's permanents at twice a general's. A
// general's Oblivion Stone then traded 13 of its own team's nonland
// permanents for the other team's 10, with that emperor on 40 life:
// +30.61, where at 1× it is −0.50. With the switch on, the loss a wipe
// deals an emperor's board is divided by EmperorWeight before ScoreEval
// doubles it again, so every swept permanent counts once whoever controls
// it. The emperor's life, and a targeted removal's price, keep ADR 0250's
// weight: a wipe still kills what it kills, but the general's board, the
// one that can attack the other emperor (CR 809.3c), is no longer the
// cheap side of the trade.

// sweptBoardOnce is the board loss l a wipe deals seat e, as ScoreEval
// will count it once.
func sweptBoardOnce(cfg Config, e *SeatEval, l float64) float64 {
	if !cfg.SweepEmperorBoardOnce || e == nil || !e.Emperor {
		return l
	}
	return l / EmperorWeight
}
