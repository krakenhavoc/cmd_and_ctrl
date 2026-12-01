package game

import "github.com/google/uuid"

// move_entry_sacrifice.go — "puts that land onto the battlefield then
// sacrifices a land of their choice" as the MODIFIED entry event
// (ADR 0170 amendment 2026-11-30, #5458, Land Equilibrium).
//
// Land Equilibrium: "If an opponent who controls at least as many lands
// as you do would put a land onto the battlefield, that player instead
// puts that land onto the battlefield then sacrifices a land of their
// choice." CR 614.1a makes it a replacement effect and CR 614.6 makes
// the entry-then-sacrifice the event that happens instead: it is not a
// trigger, so nobody can respond between the entry and the sacrifice.
//
// A Replace callback must not emit an event or queue a prompt (a window
// is open, and the entry may still pause or be cancelled), so the
// replacement only DECLARES the sacrifice on the entry event, as
// TakeExtraTurnAfterReplacedMoveForEffect declares an extra turn on a
// move (ADR 0188). The entry's finisher lands the permanent, announces
// it, runs its "as enters" hooks, and then asks the player for the land
// (runEntryHooksLocked → queueSacrificesAfterEntryLocked). The prompt is
// table-blocking, so no player receives priority and no trigger is put
// on the stack until it is answered: the landed permanent's own landfall
// triggers wait behind it, as the modified event's do (CR 614.6).
//
// The land just put onto the battlefield is a legal choice: it is on
// the battlefield under that player's control by then (CR 701.21a). A
// player with no land they can sacrifice is not asked (CR 614.6: the
// impossible instruction is ignored). A later replacement that sends
// the land elsewhere does not cancel the sacrifice either; the player
// still sacrifices a land if they have one.

// entrySacrificeInstruction is one declared "then sacrifices a land of
// their choice": who sacrifices and the source the prompt credits. Both
// are fixed as the replacement applies.
type entrySacrificeInstruction struct {
	Source uuid.UUID
	Player uuid.UUID
}

// SacrificeLandAfterReplacedEntryForEffect declares, from a replacement's
// Replace callback, that the modified battlefield entry is followed at
// once by `player` sacrificing a land of their choice (Land Equilibrium,
// CR 614.6).
//
// Returns ErrInvalidParam for an event that is not a move onto the
// battlefield.
//
// Caller must hold g.mu (Replace callbacks always do).
func (g *Game) SacrificeLandAfterReplacedEntryForEffect(ev *ReplacementEvent, source, player uuid.UUID) error {
	if ev == nil || ev.Kind != RepEventMove || ev.NewZone != ZoneBattlefield {
		return ErrInvalidParam
	}
	if player == uuid.Nil {
		return nil
	}
	// A fresh backing array: an undo snapshot taken while this event was
	// paused shares the old one (cloneReplacementResume copies too).
	n := len(ev.sacrificeAfterEntry)
	ev.sacrificeAfterEntry = append(ev.sacrificeAfterEntry[:n:n], entrySacrificeInstruction{Source: source, Player: player})
	return nil
}

// entrySacrificeLandSpec is "a land of their choice": any land the
// player controls, read off the permanent's current characteristics.
func entrySacrificeLandSpec() *TargetSpec {
	return &TargetSpec{
		Mode: "permanent", Label: "a land", Min: 1, Max: 1,
		Zones: []ZoneKind{ZoneBattlefield},
		CardOK: func(_ *Game, _ uuid.UUID, c Card, _ ZoneKind) bool {
			return c.IsLand()
		},
	}
}

// queueSacrificesAfterEntryLocked asks each declared sacrifice, in the
// order the replacements applied, and clears the list so a re-run of the
// hooks cannot ask twice. Run once the permanent has landed and been
// announced; a player who has left the game is not asked
// (QueueChoiceForEffect drops it).
//
// Caller must hold g.mu.
func (g *Game) queueSacrificesAfterEntryLocked(ev *ReplacementEvent) {
	if ev == nil || len(ev.sacrificeAfterEntry) == 0 {
		return
	}
	in := ev.sacrificeAfterEntry
	ev.sacrificeAfterEntry = nil
	for _, s := range in {
		g.queueSacrificePromptLocked(s.Source, s.Player, entrySacrificeLandSpec(), "sacrifice a land", uuid.Nil, "")
	}
}
