package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// sweep_x_floor.go is data78's Config.SweepXFloor (#8025): Martial
// Coup's "If X is 5 or more, destroy all other creatures" declared a
// sweep with no X floor, so a cast at X = 3 was priced as a wipe ("cast
// wipe (+7.91)", seed 7878302 round 8) and destroyed nothing, while the
// card's Partial, which stood for the X condition, halved the real wipe
// at X of 5 or more. The card now declares Sweep.MinX 5 and no Partial:
// below the floor the sweep takes nothing, and at it every creature on
// the battlefield goes (the Soldiers it spares are the ones it makes).
//
// Off (BaselineConfig and `heuristic-without:SweepXFloor`), a sweep with
// a floor is read as before #8025: at every X, as a partial sweep.

// sweepBelowXFloor reports whether a sweep with a declared X floor
// takes nothing at the announced X.
func sweepBelowXFloor(s *protocol.SweepView, x int) bool {
	return s.MinX > 0 && x < s.MinX
}

// legacyXFloorSweeps is the off path: a sweep with an X floor is read
// at every X, partially, as Martial Coup was declared before #8025.
func legacyXFloorSweeps(sweeps []protocol.SweepView) []protocol.SweepView {
	var out []protocol.SweepView
	for i, s := range sweeps {
		if s.MinX == 0 {
			continue
		}
		if out == nil {
			out = append([]protocol.SweepView(nil), sweeps...)
		}
		out[i].MinX = 0
		out[i].Partial = true
	}
	if out == nil {
		return sweeps
	}
	return out
}
