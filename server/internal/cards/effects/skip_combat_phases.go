package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// skip_combat_phases.go — the card side of "target player skips all
// combat phases of their next turn" (S79, #5075; CR 500.11, 614.10).
//
// TargetPlayerSkipsCombatPhasesOfNextTurn writes a record
// (game.SkipCombatPhasesOfNextTurnForEffect) that the engine arms as
// that player's next turn really begins, and every combat phase of that
// turn is then skipped, one added later in the turn included. It never
// touches the turn in progress: cast during the target's own turn (a
// copy, or a controlled turn), it waits for the next one (CR 614.10).
// Two of them skip the combat phases of the player's next two turns
// (CR 614.10a).

// TargetPlayerSkipsCombatPhasesOfNextTurn is "target player skips all
// combat phases of their next turn" (False Peace; Empty City Ruse's
// "target opponent"), reading the player from the card's player target
// slot. A target that left the game in response is no longer legal (CR
// 608.2b), so the effect does nothing for it.
type TargetPlayerSkipsCombatPhasesOfNextTurn struct{}

// Apply implements Primitive. It writes a record and never fails.
func (TargetPlayerSkipsCombatPhasesOfNextTurn) Apply(ctx *Context) error {
	label := ""
	if ctx.Item != nil {
		label = ctx.Item.Label
	}
	// One effect: a team it reaches through both players skips the
	// combat phases of one turn (CR 805.8).
	ctx.Game.SkipCombatPhasesOfNextTurnForPlayersForEffect(LegalTargetPlayers(ctx), ctx.Source(), label)
	return nil
}

// DamagedPlayerSkipsNextCombatPhase is "that player skips their next
// combat phase" on a "deals combat damage to a player" trigger (Blinding
// Angel, #5838; CR 500.11, 614.10): the damaged player, read off the
// damage event, skips ONE combat phase, the next one of theirs that would
// begin, in whatever turn it falls (game.SkipNextCombatPhaseForEffect).
// A turn with two combat phases loses only the first, and two of these
// skip two (CR 614.10a). Not targeted, so hexproof does not stop it. A
// player who has left the game in response skips nothing.
func DamagedPlayerSkipsNextCombatPhase(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	label := ""
	if item != nil {
		label = item.Label
	}
	g.SkipNextCombatPhaseForEffect(ctx.Trigger().Event.Target, ctx.Source(), label)
	return nil
}

// LegalTargetPlayers is the players among ctx's still-legal targets, in
// target order.
func LegalTargetPlayers(ctx *Context) []uuid.UUID {
	var out []uuid.UUID
	for _, t := range ctx.LegalTargets() {
		if t.Kind == game.TargetPlayer {
			out = append(out, t.ID)
		}
	}
	return out
}
