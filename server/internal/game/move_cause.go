package game

import "github.com/google/uuid"

// move_cause.go — WHAT moved a card, on the zone-change event (#1320,
// ADR 0013 §5ad).
//
// Before this, EventZoneMove said where a card went and, for some
// routes, which player's action it was (Actor) and which card asked
// (Source). Neither answers the question a "whenever a spell or
// ability YOU CONTROL exiles one or more permanents" trigger asks
// (Ranar the Ever-Watchful): Actor is empty on the plain exile route,
// and Source is empty too, so an airbend, a Swords to Plowshares and a
// sandbox drag into exile all looked the same.
//
// # Where the cause comes from
//
// A card leaves a zone for one of five reasons, and the route names
// the reason when its caller knows it:
//
//   - a COST (CR 601.2h, 602.2b): exile_cost.go, return_cost.go and a
//     cost discard say so, and name the payer;
//   - a SPECIAL ACTION (CR 116.2): foretell and suspend;
//   - a RULE with no spell or ability behind it: a spell leaving the
//     stack as the last step of its own resolution (CR 608.2n), the
//     cleanup step's discard (CR 514.1);
//   - a MANUAL sandbox move, which is nobody's spell or ability;
//   - an EFFECT — a resolving spell or ability. This is the one the
//     route does NOT have to name: every effect exit in the engine
//     runs while that item is resolving, so routeCardToZoneLocked
//     fills it from Game.resolving (resolving_item.go). That slot is
//     set for spells AND abilities, and it survives every paused
//     continuation of the resolution that opened it, because a
//     resolution-time prompt blocks the table.
//
// Inferring the effect case rather than asking ~40 exit callers to
// thread the item through is the same choice #529 made for the
// CR 903.9 window: the defect would be structural if the cause were
// opened by individual movers, because a new mover would forget it.
// The explicit kinds exist precisely so the inference is never asked
// in the one window where Game.resolving is stale — after a
// resolution has finished and before play moves on, a player can pay
// a cost or perform a special action, and neither of those is the
// previous spell's doing.
//
// # What it does not cover (declared)
//
//   - The destroy / sacrifice / SBA exit (executeBattlefieldLeaveLocked)
//     carries no cause. A destruction a replacement turns into an exile
//     (Rest in Peace) is therefore not recorded as "the spell exiled
//     it". Weaker than printed for a Ranar reading it, never stronger.
//   - A zone move that bypasses the route (the leaving-player cleanup's
//     raw MoveCard) emits no zone-change event at all, so there is
//     nothing to stamp.

// MoveCauseKind is why a card changed zones. The zero value on an
// EVENT means "nothing recorded"; on a ROUTE it means "infer it"
// (see routeCardToZoneLocked).
type MoveCauseKind string

const (
	// MoveCauseEffect is a resolving spell or ability's instruction.
	// Event.CauseController is that item's controller and
	// Event.CauseItem its stack-item ID.
	MoveCauseEffect MoveCauseKind = "effect"

	// MoveCauseCost is a cost being paid for a spell or ability.
	// CauseController is the paying player.
	MoveCauseCost MoveCauseKind = "cost"

	// MoveCauseCraftCost is a cost being paid for a CRAFT ability's
	// materials (CR 702.167a): MoveCauseCost's sibling, so "exiled while
	// you're activating a craft ability" (Market Gnome) can tell them from
	// any other cost. CauseController is the paying player.
	MoveCauseCraftCost MoveCauseKind = "craft_cost"

	// MoveCauseSpecialAction is a special action (CR 116.2) — foretell,
	// suspend. CauseController is the player taking it.
	MoveCauseSpecialAction MoveCauseKind = "special_action"

	// MoveCauseRule is a move the rules make with no spell or ability
	// behind it: a spell put into a graveyard as it finishes resolving,
	// the cleanup step's discard.
	MoveCauseRule MoveCauseKind = "rule"

	// MoveCauseManual is a sandbox move made by hand.
	MoveCauseManual MoveCauseKind = "manual"
)

// MoveCause is the cause a route carries onto its events.
type MoveCause struct {
	Kind MoveCauseKind

	// Controller is the player responsible: the resolving item's
	// controller for an effect, the payer for a cost, the player
	// taking a special action.
	Controller uuid.UUID

	// Item is the stack item whose resolution moved the card
	// (MoveCauseEffect), or the spell being cast whose cost moved it
	// (MoveCauseCost from spellCostCause, #4281; other costs leave it
	// zero). Equal to the spell's card ID for a
	// spell, a minted ID for an ability — see StackItem.ID.
	Item uuid.UUID

	// Triggered says the effect's item is a triggered ability (#6099):
	// "triggered abilities you control can't cause you to sacrifice or
	// exile creature tokens you control" (The Master, Multiplied) asks
	// what KIND of item it is, after its resolution has closed too
	// (a keyed prompt carries it as PendingChoice.PayCauseTriggered).
	// Never stamped on an event.
	Triggered bool
}

// spellCostCause is the cause of a move that pays a cost of the spell
// being cast (#4281): the caster, and the spell as the item. Delve's and
// escape's exiles, a pitch and a return name it, so a cast made from
// inside a resolution is never read as that resolution's effect.
func spellCostCause(caster, spell uuid.UUID) MoveCause {
	return MoveCause{Kind: MoveCauseCost, Controller: caster, Item: spell}
}

// resolutionCauseLocked is the cause of a move made while a stack item
// is resolving, and the zero MoveCause when nothing is. Caller must
// hold g.mu.
func (g *Game) resolutionCauseLocked() MoveCause {
	if g.carriedCause != nil {
		return g.carriedCause.MoveCause
	}
	// #4279: the slot is stale once the resolution has closed (a
	// non-blocking pay-unless answered after the table moved on). With
	// nothing open, nothing is resolving, unless the caller carries a
	// cause (carriedCause).
	if !g.resolutionOpen || g.resolving == nil || g.resolving.item == nil {
		return MoveCause{}
	}
	it := g.resolving.item
	return MoveCause{Kind: MoveCauseEffect, Controller: it.Controller, Item: it.ID, Triggered: it.Kind == StackItemTriggered}
}

// carriedCause is a cause a caller hands the engine for one call, with
// the card that asked (#4279). See Game.carriedCause.
type carriedCause struct {
	MoveCause
	Source uuid.UUID
}

// withCarriedCauseLocked runs fn with c as the cause of every effect
// move it makes, in place of the resolving slot. A zero cause runs fn
// as it was. Caller must hold g.mu.
func (g *Game) withCarriedCauseLocked(c carriedCause, fn func() error) error {
	if c.Kind == "" {
		return fn()
	}
	prev := g.carriedCause
	g.carriedCause = &c
	defer func() { g.carriedCause = prev }()
	return fn()
}

// carriedCauseOfChoice is the cause a prompt was queued under (#4279,
// #4281): a keyed pay-unless's, or a follow-up prompt a keyed branch
// queued while it ran under one (QueueChoiceForEffect stamps it). The
// zero carriedCause, which withCarriedCauseLocked runs as it was, when
// the prompt carries none. The source is the prompt's own.
func carriedCauseOfChoice(c *PendingChoice) carriedCause {
	if c == nil || c.PayCauseController == uuid.Nil {
		return carriedCause{}
	}
	return carriedCause{
		MoveCause: MoveCause{Kind: MoveCauseEffect, Controller: c.PayCauseController, Item: c.PayCauseItem, Triggered: c.PayCauseTriggered},
		Source:    c.Source,
	}
}

// resolutionSourceLocked is the card behind resolutionCauseLocked's
// cause, uuid.Nil when there is none.
func (g *Game) resolutionSourceLocked() uuid.UUID {
	if g.carriedCause != nil {
		return g.carriedCause.Source
	}
	if !g.resolutionOpen || g.resolving == nil || g.resolving.item == nil {
		return uuid.Nil
	}
	return g.resolving.item.SourceCardID
}

// stampCause copies a cause onto an event. A zero cause leaves the
// event exactly as it was.
func (c MoveCause) stampCause(ev *Event) {
	if c.Kind == "" {
		return
	}
	ev.Cause = c.Kind
	ev.CauseController = c.Controller
	ev.CauseItem = c.Item
}

// discardMoveCause maps a discard's CR 701.9a cause onto the move
// cause its events carry: a cost discard names its payer, the cleanup
// step's is a rule, and an effect's is left for routeCardToZoneLocked
// to fill from the resolving item.
func discardMoveCause(c DiscardCause, player uuid.UUID) MoveCause {
	switch c {
	case DiscardCauseCost:
		return MoveCause{Kind: MoveCauseCost, Controller: player}
	case DiscardCauseCleanup:
		return MoveCause{Kind: MoveCauseRule}
	case DiscardCauseSpecialAction:
		// #6224, CR 116.2e: the player's own special action.
		return MoveCause{Kind: MoveCauseSpecialAction, Controller: player}
	}
	return MoveCause{}
}

// DiscardCausedByOpponentOf reports whether an event is `player`
// discarding a card because a resolving spell or ability an OPPONENT
// controls told them to — the triggered half of "if a spell or ability
// an opponent controls causes you to discard" (ADR 0153 §4: Sand Golem,
// Psychic Purge, Spiritual Focus). The cause controller is the stack
// item's (CR 113.8), so a stolen permanent's ability is its thief's. A
// cost, the cleanup discard and the player's own spells are never an
// opponent's. A teammate is not an opponent (CR 102.3).
func DiscardCausedByOpponentOf(g *Game, ev Event, player uuid.UUID) bool {
	return ev.Kind == EventDiscardCard && player != uuid.Nil &&
		ev.Actor == player && ev.Cause == MoveCauseEffect &&
		ev.CauseController != uuid.Nil && opponentsOrNoGame(g, player, ev.CauseController)
}

// ExiledBySpellOrAbilityOf reports whether a zone-change event is a
// card moved INTO EXILE by a resolving spell or ability that `player`
// controls — the "a spell or ability you control exiles" clause
// (Ranar the Ever-Watchful, #1320). The source zone is the caller's
// to check: Ranar asks about permanents, so it also wants
// ev.OldZone == ZoneBattlefield.
func ExiledBySpellOrAbilityOf(ev Event, player uuid.UUID) bool {
	return ev.Kind == EventZoneMove && ev.NewZone == ZoneExile &&
		ev.Cause == MoveCauseEffect && player != uuid.Nil &&
		ev.CauseController == player
}
