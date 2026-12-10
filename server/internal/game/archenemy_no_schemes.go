package game

// archenemy_no_schemes.go — "Schemes can't be set in motion that turn" (All in
// Good Time, GAP7 batch f218, seam S7-19, ADR 0231, #6479).

// ModSchemesCantBeSetInMotion is the rules gate "schemes can't be set in
// motion this turn" (CR 701.32, 614.17): while a ScopeGame record of this kind
// is in force no scheme is set in motion, by the precombat main phase's
// turn-based action (CR 904.9) or by an effect that says to. TakeExtraTurn's
// DuringThatTurn queues it with the extra turn, so it covers exactly that
// turn and none of the one the ability resolved in. Reads nothing. On-disk
// identity: never renamed, never reused.
const ModSchemesCantBeSetInMotion ModKind = "schemesCantBeSetInMotion"

// schemesCantBeSetInMotionLocked reports whether a ModSchemesCantBeSetInMotion
// record is in force. Reads only.
//
// Caller must hold g.mu (read or write).
func (g *Game) schemesCantBeSetInMotionLocked() bool {
	for i := range g.ScopedEffects {
		if scopedEffectHasMod(&g.ScopedEffects[i], ModSchemesCantBeSetInMotion) {
			return true
		}
	}
	return false
}
