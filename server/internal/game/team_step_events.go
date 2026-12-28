package game

import (
	"strings"

	"github.com/google/uuid"
)

// team_step_events.go is ADR 0248 §7's slice 2c for the "at the
// beginning of" step events: under shared team turns (CR 805.4, 810.2)
// the team's upkeep, draw step, precombat main phase and end step are
// each of its players' too.
//
//	805.4d  An ability that triggers at the beginning of a step or phase
//	        may trigger multiple times if it triggers at the beginning of
//	        "each player's" or "each opponent's" step or phase. These
//	        abilities trigger once for each appropriate player if the
//	        ability's trigger condition, effect, or intervening "if"
//	        clause refers to "that player," "that opponent," or similar.
//
// # One event per active player
//
// The step event (EventBeginUpkeep, EventBeginDrawStep,
// EventBeginPrecombatMain, EventBeginEndStep) is emitted once per
// active-team player still in the game, the active seat first and then
// its teammates in seat order, each naming that player as its Actor. So
// a teammate's "at the beginning of your upkeep" sees its own event,
// and so do the engine's readers that compare the Actor with a player:
// suspend's and an exile countdown's ticks, the initiative's venture,
// the monarch's and the head chef's end-step draws. At a table without
// shared team turns there is one active player and one event, exactly
// as before.
//
// # Once, unless it names that player
//
// A trigger whose condition does not tell the two events apart ("at the
// beginning of each upkeep", "each opponent's end step" on the other
// team's turn) would match both. The emissions after the first are
// echoes: a match of the same ability of the same object that already
// matched an earlier emission of this step is dropped, unless the
// ability refers to "that player" or "that opponent" (CR 805.4d), and
// then it triggers once for each player. Whether it does is read off
// the object's rules text (stepTriggerNamesThatPlayer): a row
// declares nothing about its wording, and the text is what the rule is
// about.
//
// # The beginning of combat
//
// EventStepBegan announces that step, once, for the active seat. Only
// abilities that name "that player" need the other active players, so
// EventTeammateBeginCombat names each of them straight after it, and a
// table without shared team turns gets no new event. Only those
// abilities watch it, so no echo is dropped.
//
// The bookkeeping is transient: it exists only while the step's events
// are being emitted, inside one write lock, so it is never on a
// snapshot or a clone.

// teamStepEcho is the step event being emitted once per active player.
type teamStepEcho struct {
	kind EventKind
	// actor is the player the emission in progress names.
	actor uuid.UUID
	// repeat is set for every emission after the first.
	repeat bool
	// matched are the abilities that matched an earlier emission.
	matched map[teamStepMatch]bool
}

// teamStepMatch names one ability of one object.
type teamStepMatch struct {
	object uuid.UUID
	row    catalogRowID
	key    string
}

// activeTeamPlayersLocked is the active seat's player and then, under
// shared team turns, each teammate still in the game in seat order
// (CR 805.4a). One player at a table without teams; nil before there is
// an active seat.
//
// Caller must hold g.mu.
func (g *Game) activeTeamPlayersLocked() []uuid.UUID {
	if g.Turn.ActiveSeat < 0 || g.Turn.ActiveSeat >= len(g.Seats) || g.Seats[g.Turn.ActiveSeat] == nil {
		return nil
	}
	out := []uuid.UUID{g.Seats[g.Turn.ActiveSeat].ID}
	for _, q := range g.activeTeammatesLocked() {
		out = append(out, q.ID)
	}
	return out
}

// emitStepEventForActiveTeamLocked emits a step's "at the beginning of"
// event once for each active player (see the file comment). At a table
// without shared team turns it is the one EmitEvent it replaces.
//
// Caller must hold g.mu in write mode.
func (g *Game) emitStepEventForActiveTeamLocked(kind EventKind) {
	players := g.activeTeamPlayersLocked()
	if len(players) == 0 {
		return
	}
	if len(players) == 1 {
		g.EmitEvent(Event{Kind: kind, Actor: players[0]})
		return
	}
	prev := g.teamStepEcho
	echo := &teamStepEcho{kind: kind, matched: map[teamStepMatch]bool{}}
	g.teamStepEcho = echo
	defer func() { g.teamStepEcho = prev }()
	for i, id := range players {
		echo.actor, echo.repeat = id, i > 0
		g.EmitEvent(Event{Kind: kind, Actor: id})
	}
}

// emitTeammatesBeginCombatLocked emits EventTeammateBeginCombat for each
// active player after the active seat's; none without shared team turns.
//
// Caller must hold g.mu in write mode.
func (g *Game) emitTeammatesBeginCombatLocked() {
	for _, p := range g.activeTeammatesLocked() {
		g.EmitEvent(Event{Kind: EventTeammateBeginCombat, Actor: p.ID})
	}
}

// teamStepEchoDropsLocked reports whether this match is an echo CR
// 805.4d does not let trigger again: the event is a repeat emission of
// the team's step event, the same ability of the same object matched an
// earlier one, and the ability does not refer to that player. A first
// emission's matches are recorded here.
//
// Caller must hold g.mu in write mode.
func (g *Game) teamStepEchoDropsLocked(ev Event, source Card, t TriggeredAbility) bool {
	e := g.teamStepEcho
	if e == nil || ev.Kind != e.kind || ev.Actor != e.actor {
		return false
	}
	m := teamStepMatch{object: source.InstanceID, row: t.row, key: t.Key}
	if !e.matched[m] {
		e.matched[m] = true
		return false
	}
	return !stepTriggerNamesThatPlayer(source)
}

// stepTriggerAboutPlayerLocked is the player an instance of the source's
// step ability is for, when it triggers once for each active player
// (CR 805.4d): the event's Actor. Nil when there is one active
// player, for any other event, and for an ability that does not refer to
// that player. Read by the view and the log only (#9448).
//
// Caller must hold g.mu.
func (g *Game) stepTriggerAboutPlayerLocked(ev Event, source Card) *uuid.UUID {
	switch ev.Kind {
	case EventBeginUpkeep, EventBeginDrawStep, EventBeginPrecombatMain, EventBeginEndStep, EventTeammateBeginCombat:
	case EventStepBegan:
		if ev.Step != StepBeginCombat {
			return nil
		}
	default:
		return nil
	}
	if len(g.activeTeamPlayersLocked()) < 2 || !stepTriggerNamesThatPlayer(source) {
		return nil
	}
	return &ev.Actor
}

// AboutPlayer is the player this triggered ability's instance is for
// (TriggerContext.AboutPlayer), or nil.
func (s *StackItem) AboutPlayer() *uuid.UUID {
	if s == nil || s.Trigger == nil {
		return nil
	}
	return s.Trigger.AboutPlayer
}

// stepTriggerNamesThatPlayer reports whether the object's rules
// text has an "at the beginning of each player's / each opponent's"
// ability that refers to "that player" or "that opponent" (CR 805.4d).
//
// It reads the paragraphs (CR 113.2c), not the whole text, so a "that
// player" in another ability does not count; a card with two such step
// abilities, only one of which names the player, is read as naming it
// for both. An emblem's text is its catalog entry's: it has no card for
// the database to know (CR 114.1). An object with no text (a test stub, an
// engine trigger) names nobody, so it triggers once.
func stepTriggerNamesThatPlayer(source Card) bool {
	text := RulesTextOf(&source)
	if source.IsEmblem() {
		if def := catalogDef(CatalogKey(source)); def != nil && def.Emblem != nil {
			text = def.Emblem.Text
		}
	}
	if text == "" {
		return false
	}
	for _, para := range strings.Split(strings.ToLower(text), "\n") {
		if !strings.Contains(para, "at the beginning of") {
			continue
		}
		if !strings.Contains(para, "each player's") && !strings.Contains(para, "each opponent's") &&
			!strings.Contains(para, "each other player's") {
			continue
		}
		if strings.Contains(para, "that player") || strings.Contains(para, "that opponent") {
			return true
		}
	}
	return false
}

// ActivePlayersLocked is every active player, the active seat's first:
// under shared team turns the active team's players still in the game
// (CR 805.4a), otherwise the active seat's player alone. Nil when no
// seat is active. CR 805.9's "the active player" is one of them, chosen
// by the ability's controller (effects.TheActivePlayerThen).
//
// Caller must hold g.mu.
func (g *Game) ActivePlayersLocked() []uuid.UUID {
	return g.activeTeamPlayersLocked()
}
