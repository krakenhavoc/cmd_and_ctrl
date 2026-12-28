package game

// hand_size_discard.go — how many cards the cleanup step's discard asks
// for. CR 514.1: "if the active player's hand contains more cards than
// their maximum hand size (normally seven), they discard enough cards to
// reduce their hand size to that number."
//
// Game.DiscardPending records the number, for the prompt, the bots and
// the wire. The hand and the maximum can both change while the prompt is
// open: a card moved or drawn by hand, an opponent whose Jin-Gitaxias
// leaves the game with them. The number is therefore brought up to date
// after every action, because a stale one could be more cards than the
// hand holds, and then no answer was ever accepted.

// cleanupDiscardOwedLocked is how many cards p's hand is over their
// maximum hand size, and never below zero.
//
// #338: the cap is DERIVED, not read straight off the player. A Thought
// Vessel on the battlefield lifts it without ever writing to
// Player.MaxHandSize, so nothing has to be restored when the permanent
// leaves.
//
// Caller must hold g.mu.
func (g *Game) cleanupDiscardOwedLocked(p *Player) int {
	if p == nil || p.Eliminated || p.Hand == nil {
		return 0
	}
	limit := g.EffectiveMaxHandSizeLocked(p)
	if limit == NoMaxHandSize {
		return 0
	}
	return max(0, p.Hand.Size()-limit)
}

// SettleHandSizeDiscard brings the number of cards a cleanup discard
// asks for up to date, and finishes the step when nobody owes one any
// more. The dispatcher calls it after every action (actions.Dispatch),
// and the server after restoring a table. A no-op in every other state.
//
// Caller must NOT hold g.mu.
func (g *Game) SettleHandSizeDiscard() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.settleHandSizeDiscardLocked()
}

// settleHandSizeDiscardLocked is SettleHandSizeDiscard under the
// caller's lock. It waits while a prompt holds the table: that can be a
// discard of this step part-way through its cards, whose continuation
// (cleanupDiscarded) does the same count once they have all landed.
//
// Only a player who already owes a discard is counted again. The others
// were within their maximum, or have discarded.
//
// Caller must hold g.mu in write mode.
func (g *Game) settleHandSizeDiscardLocked() {
	if len(g.DiscardPending) == 0 || g.State != StateActive || g.Turn.Step != StepCleanup ||
		g.blockingChoiceLocked() != nil {
		return
	}
	g.RecomputeLayersIfStaleLocked()
	for id := range g.DiscardPending {
		if over := g.cleanupDiscardOwedLocked(g.playerByIDLocked(id)); over > 0 {
			g.DiscardPending[id] = over
		} else {
			delete(g.DiscardPending, id)
		}
	}
	if len(g.DiscardPending) > 0 {
		return
	}
	g.DiscardPending = nil
	if g.Turn.PriorityHolder == NoPriority {
		g.exitCleanupStepOnAnswerLocked()
	}
}
