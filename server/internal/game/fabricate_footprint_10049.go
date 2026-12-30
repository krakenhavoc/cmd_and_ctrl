package game

import "github.com/google/uuid"

// fabricate_footprint_10049.go — what the trigger-order check makes of
// fabricate (#10049: Angel of Invention's "fabricate 2" asked "The game
// can't yet compare Angel of Invention's trigger" beside any partner).
//
// Fabricate N is "When this permanent enters, you may put N +1/+1 counters
// on it. If you don't, create N 1/1 colorless Servo artifact creature
// tokens" (its reminder text). The choice is made as the item resolves, and a
// source that has left the battlefield by then can't take the counters, so
// the Servos are made without asking (effects.fabricateChoice).
//
// THE TWO ANSWERS. The step is read as both of them, the union of what
// either answer can do, as FootprintCreateOneOfTokens reads its options
// (#3556): N +1/+1 counters on the source, as FootprintCounterOnSource, and
// the Servos, as the FootprintCreateToken step in Options. An item beside
// it that touches neither the source nor what a Servo's entry can reach
// gives the same game whichever answer is picked, in either order.
//
// THE DECISION. While the source is on the battlefield the item is an
// optional one its controller decides (optionalOrderShows, #7821): another
// item that shows them a hidden card first, or that itself decides
// something, can change the answer, and the batch asks. A source that has
// already left decides nothing: only the Servos are read.

// FootprintFabricate: fabricate N. N is the number of +1/+1
// counters, and Options holds the one FootprintCreateToken step of the N
// Servos an answer of "no" makes. See fabricate_footprint_10049.go.
const FootprintFabricate FootprintKind = "fabricate"

// addFabricateLocked adds a FootprintFabricate step.
//
// Caller must hold g.mu.
func (g *Game) addFabricateLocked(a *triggerAccess, t *StackItem, s FootprintStep, targets []uuid.UUID) bool {
	if s.N <= 0 || len(s.Options) != 1 {
		return false
	}
	servos := s.Options[0]
	if servos.Kind != FootprintCreateToken || servos.N != s.N || len(servos.Options) > 0 {
		return false
	}
	if z := g.findCardZoneLocked(t.SourceCardID); z != nil && z.Kind == ZoneBattlefield {
		counters := FootprintStep{Kind: FootprintCounterOnSource, N: s.N, Counter: CounterPlusOne}
		if !g.addFootprintStepLocked(a, t, counters, targets) {
			return false
		}
		a.optional, a.chooser = true, t.Controller
	}
	return g.addFootprintStepLocked(a, t, servos, targets)
}
