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
// Q1).
//
// #7924 (ADR 0009's amendment of 2026-12-24) does the same on the seat's
// own turn. There an opponent's item in the seat's own combat (Sakura-Tribe
// Elder's sacrifice as it blocks, Woe Strider's scry, Spawning Pit's
// charge) held ninjutsu, a regeneration shield or removal at a blocker,
// and the seat is the first to get priority once the item resolves (CR
// 117.3b), with the same combat to match.

// combatWaitsForStack reports whether the combat waits for the stack
// (#7852, and on the seat's own turn #7924): an opponent's item is on the stack,
// and none of the opponents' items whose threat counts now (readStack's
// threats; one buried under a harmless item counts once it is on top)
// matches a saving kind on its own.
func (w *answerWindow) combatWaitsForStack(g *game.Game, seat uuid.UUID) bool {
	if !w.oppItem {
		return false
	}
	// On the seat's own turn only an opponent's item on top waits (#7924):
	// the seat's own trigger above one is #7859's case.
	if w.active && !opponentOnTop(g, seat) {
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

// opponentOnTop reports whether the stack's top item (the highest Seq,
// CR 405.2, as ownTopTrigger reads it) is one `seat` doesn't control. A
// tie for the top (a legacy zero-Seq snapshot) names no top.
func opponentOnTop(g *game.Game, seat uuid.UUID) bool {
	var top *game.StackItem
	tied := false
	for _, item := range g.StackMeta {
		if item == nil {
			continue
		}
		switch {
		case top == nil || item.Seq > top.Seq:
			top, tied = item, false
		case item.Seq == top.Seq:
			tied = true
		}
	}
	return top != nil && !tied && top.Controller != seat
}
