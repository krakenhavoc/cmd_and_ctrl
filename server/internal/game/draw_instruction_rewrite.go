package game

import "github.com/google/uuid"

// draw_instruction_rewrite.go — "If an opponent would draw two or more
// cards, instead you and that player each draw a card" (Alms Collector,
// #6089).
//
// Like Quantum Riddler's "that many plus one" (draw_instruction.go) this is
// a replacement of the WHOLE draw instruction, not of a single draw: CR
// 121.2 makes "draw two cards" two individual draws, and no single one of
// them can see "two or more". So it is asked once, on the same synthetic
// event (ReplacementEvent.DrawInstruction), before any card is drawn. When
// it applies, the instruction becomes one draw for the drawing player and
// one draw for the effect's controller (CR 614.1a, "instead").
//
// The two draws are performed one at a time in APNAP order (CR 101.4),
// each through its own CR 614 window, by the machinery an amount
// replacement already uses for its descendants (ReplacementEvent.drawPending,
// draw_instead.go): a draw that pauses on a prompt (a dredge offer) holds
// the other behind it, and the instruction's "then" (DrawNThenForEffect)
// runs after both.
//
// It is asked again when another effect turns one draw into two or more
// ("if you would draw a card, draw two cards instead", Thought Reflection):
// that is an instruction to draw multiple cards the rewrite has just become
// applicable to (CR 121.2a, 616.2), so it is asked before the draws are
// split (splitExpandedDrawLocked). A rewrite that has applied is in the
// event's once-per-event history, which both draws inherit, so a draw it made
// is not rewritten by it again when something enlarges that draw (CR 614.5).
//
// The drawing player is the affected player and orders the instruction-level
// replacements (CR 616.1). Several rewrites of different players are asked
// about through the ordinary prompt: which one applies decides who draws.
// The rewrite and DrawInstructionExtra are not asked about: applying the
// rewrite first never leaves the drawing player with fewer cards (a Riddler
// then adds its one to the one left), so the engine makes that order.

// drawRewritesLocked is the DrawInstructionEachDrawOne effects that apply to
// ev as an instruction to draw ev.DrawCount cards, in gathered order.
//
// Caller must hold g.mu, and must have allocated the once-per-event map
// entry for ev.ID.
func (g *Game) drawRewritesLocked(ev *ReplacementEvent) []activeReplacement {
	// Read-only first: a draw no rewrite applies to must leave no trace, and
	// the ordinary gather gives new objects their serials.
	if len(g.drawRewritesFromLocked(ev, g.gatherActiveReplacementsReadOnlyLocked)) == 0 {
		return nil
	}
	return g.drawRewritesFromLocked(ev, g.gatherActiveReplacementsLocked)
}

// drawRewritesFromLocked is drawRewritesLocked over a chosen gather.
func (g *Game) drawRewritesFromLocked(ev *ReplacementEvent, gather func(*ReplacementEvent) []activeReplacement) []activeReplacement {
	// A draw from another player's library (DrawFrom) is never asked as an
	// instruction either (draw_from_library.go).
	if ev.Kind != RepEventDraw || ev.Canceled || ev.DrawCount < 2 || ev.DrawFrom != uuid.Nil {
		return nil
	}
	marked := ev.DrawInstruction
	ev.DrawInstruction = true
	defer func() { ev.DrawInstruction = marked }()
	var out []activeReplacement
	for _, a := range gather(ev) {
		if who := g.drawRewriterLocked(ev, a); a.effect.DrawInstructionEachDrawOne && who != uuid.Nil {
			out = append(out, a)
		}
	}
	return out
}

// drawRewriterLocked is the player a rewrite gives the second draw to: its
// controller, or uuid.Nil when that is the drawing player or nobody in the
// game.
//
// Caller must hold g.mu.
func (g *Game) drawRewriterLocked(ev *ReplacementEvent, a activeReplacement) uuid.UUID {
	var who uuid.UUID
	switch {
	case a.source != nil:
		who = a.source.Controller
	case a.effect.Controller != nil:
		who = a.effect.Controller(ev, g, nil)
	}
	if who == ev.DrawPlayer || !g.playerInGameLocked(who) {
		return uuid.Nil
	}
	return who
}

// settleDrawInstructionLocked applies the rewrite of a draw of two or more
// cards, if there is one, and reports whether it asked the drawing player
// which. It runs before the draw is split into single ones.
//
// Caller must hold g.mu, and must have allocated the once-per-event map
// entry for ev.ID.
func (g *Game) settleDrawInstructionLocked(ev *ReplacementEvent) (asked bool) {
	rewrites := g.drawRewritesLocked(ev)
	if len(rewrites) == 0 {
		if ev.DrawInstruction {
			// The one the player was asked about has left. The
			// instruction goes on at its own size.
			ev.DrawInstruction = false
			ev.DrawCount = g.drawInstructionSizeIfFreshLocked(ev, ev.DrawPlayer, ev.DrawCount, 0)
		}
		return false
	}
	if len(rewrites) > 1 && !sameModification(rewrites) && !ev.mustSettleNow && !g.chooserGoneLocked(ev.DrawPlayer) {
		ev.DrawInstruction = true
		g.queueReplacementOrderPromptLocked(ev, rewrites)
		return true
	}
	g.applyFirstGatheredLocked(ev, rewrites)
	return false
}

// applyDrawRewriteLocked makes the draw one for the drawing player and one
// for the rewrite's controller, in APNAP order.
//
// Caller must hold g.mu, with the rewrite already marked as applied.
func (g *Game) applyDrawRewriteLocked(ev *ReplacementEvent, a activeReplacement) {
	drawer, other := ev.DrawPlayer, g.drawRewriterLocked(ev, a)
	if other == uuid.Nil {
		return
	}
	counts := map[uuid.UUID]int{
		drawer: g.drawInstructionSizeIfFreshLocked(ev, drawer, 1, 1),
		other:  g.drawInstructionSizeLocked(other, 1),
	}
	applied := g.appliedToEventLocked(ev.ID, a.id)
	var draws []pendingDraw
	for _, seat := range g.apnapSeatsExceptLocked(uuid.Nil) {
		for i := 0; i < counts[seat]; i++ {
			d := pendingDraw{player: seat, count: 1, applied: append([]ReplacementEffectID(nil), applied...)}
			if seat == drawer {
				d.after, ev.drawAfter = ev.drawAfter, nil
			}
			draws = append(draws, d)
		}
	}
	ev.DrawInstruction = false
	ev.DrawPlayer, ev.DrawCount, ev.drawAfter = draws[0].player, 1, draws[0].after
	ev.drawPending = append(draws[1:], ev.drawPending...)
}

// drawInstructionSizeIfFreshLocked is drawInstructionSizeLocked for an
// instruction nothing but `rewrites` effects has applied to yet. A draw
// another effect enlarged was sized as its instruction began, and keeps n.
//
// Caller must hold g.mu.
func (g *Game) drawInstructionSizeIfFreshLocked(ev *ReplacementEvent, playerID uuid.UUID, n, rewrites int) int {
	if len(g.replacementsAppliedThisEvent[ev.ID]) > rewrites {
		return n
	}
	return g.drawInstructionSizeLocked(playerID, n)
}

// drawInstructionRunLocked performs a "draw n cards" instruction by
// playerID: the instruction-level replacements first (the rewrite above,
// then DrawInstructionExtra), then the individual draws, then `then`.
//
// Caller must hold g.mu.
func (g *Game) drawInstructionRunLocked(playerID uuid.UUID, n int, then DrawThen) error {
	ev := &ReplacementEvent{
		Kind: RepEventDraw, Actor: playerID, DrawPlayer: playerID,
		DrawCount: n, drawThen: then,
	}
	// Asked read-only first: an ordinary instruction mints no event ID.
	if len(g.drawRewritesFromLocked(ev, g.gatherActiveReplacementsReadOnlyLocked)) == 0 {
		return g.drawRunLocked(playerID, g.drawInstructionSizeLocked(playerID, n), then)
	}
	ev.ID = ReplacementEventID(g.nextReplacementEventID.Add(1))
	if g.replacementsAppliedThisEvent == nil {
		g.replacementsAppliedThisEvent = make(map[ReplacementEventID]map[ReplacementEffectID]bool)
	}
	g.replacementsAppliedThisEvent[ev.ID] = make(map[ReplacementEffectID]bool)
	if g.settleDrawInstructionLocked(ev) {
		return nil
	}
	_, err := g.drawEventLocked(ev)
	return err
}
