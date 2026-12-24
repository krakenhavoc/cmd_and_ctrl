package legal

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// answer_window_combat_waits.go is #7852 (ADR 0009's amendment of
// 2026-12-24): on an opponent's turn, a combat that involves the seat
// matches nothing while an opponent's item that threatens nothing of the
// seat's is on the stack.
//
// readCombat matched the combat kinds whatever was on the stack, so a
// move matched only by the combat (Trostani's populate, a flash creature,
// a sacrifice outlet once blockers are declared) stopped the seat under
// each of an opponent's attack triggers and then again on the empty
// stack. pass37's audit saw Trostani, Selesnya's Voice hold 30 such
// stops under Sun Titan's and Beastmaster Ascension's triggers.
//
// The empty-stack window always follows. An item resolves only after
// every player passes in succession with it on top, the active player
// then gets priority again in the same step (CR 117.3b, 117.4, 608.1),
// and the step ends only when everyone passes with the stack empty (CR
// 500.2). The same combat matches the same move there. This is #7434's
// reading of the seat's own trigger on top (ownTopHold, the owner's rule
// on #6999), applied to an opponent's harmless item, as #7173 (the
// owner's option 2) holds a threat back under one.
//
// What still matches under such an item: everything the stack itself
// matches (a counter, restrict, graveyard), an opponent's item that
// threatens the seat (readStack's saving kinds: a target on the seat's
// creature, a sweep, an edict), and every move with no verdict (removal,
// Q1). The seat's own turn is unchanged.

// combatWaitsForStack reports whether the combat waits for the stack
// (#7852): it is an opponent's turn, an opponent's item is on the stack,
// and none of the opponents' items whose threat counts now (readStack's
// threats; one buried under a harmless item counts once it is on top)
// matches a saving kind on its own.
func (w *answerWindow) combatWaitsForStack(g *game.Game, seat uuid.UUID) bool {
	if w.active || !w.oppItem {
		return false
	}
	for _, e := range w.threats {
		if e.controller == seat || e.item.EndsOnlyExpiredGoads() {
			continue
		}
		var alone answerWindow
		alone.readStackEntries(g, seat, []stackEntry{e})
		if alone.matched.HasAny(savingAnswers) {
			return false
		}
	}
	return true
}
