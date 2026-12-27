package game

import "github.com/google/uuid"

// trigger_player_reads.go — an intervening "if" that reads a life total
// or a hand size (#7660, ADR 0018's #7660 amendment). A board condition
// (FootprintCondBoard) says nothing about either, so a condition that
// asks "if you have 5 or less life" declares the read here, and
// conflicts with an item that moves that player's life the way that
// could turn the answer.

// FootprintPlayerFact is the fact about a player a condition reads.
type FootprintPlayerFact string

const (
	// FootprintLifeTotal: the player's life total.
	FootprintLifeTotal FootprintPlayerFact = "life_total"
	// FootprintHandSize: how many cards are in the player's hand (or
	// which: a draw is the only described step that changes either).
	FootprintHandSize FootprintPlayerFact = "hand_size"
)

// FootprintPlayers is whose fact a condition reads, relative to the
// item.
type FootprintPlayers string

const (
	// FootprintYou: the item's controller.
	FootprintYou FootprintPlayers = "you"
	// FootprintOpponents: every opponent of the item's controller.
	FootprintOpponents FootprintPlayers = "opponents"
	// FootprintEachPlayer: every player.
	FootprintEachPlayer FootprintPlayers = "each_player"
	// FootprintThatPlayer: the player who is the actor of the trigger's
	// event ("at the beginning of each opponent's upkeep, if that player
	// …").
	FootprintThatPlayer FootprintPlayers = "that_player"
)

// FootprintBrokenBy is which way the fact has to move to turn a
// condition that holds into one that does not.
type FootprintBrokenBy string

const (
	// FootprintBrokenByEither: a move either way might ("exactly 1
	// life"). The zero value, and the conservative one.
	FootprintBrokenByEither FootprintBrokenBy = ""
	// FootprintBrokenByRise: only a rise ("5 or less life").
	FootprintBrokenByRise FootprintBrokenBy = "rise"
	// FootprintBrokenByFall: only a fall ("seven or more cards in
	// hand").
	FootprintBrokenByFall FootprintBrokenBy = "fall"
)

// FootprintPlayerRead is one fact about players a condition reads.
type FootprintPlayerRead struct {
	Fact     FootprintPlayerFact
	Of       FootprintPlayers
	BrokenBy FootprintBrokenBy
}

// addPlayerReadsLocked adds a condition's player reads to the access, or
// reports that the check cannot say whose they are.
//
// A direction is worth something only while the condition holds: a rise
// cannot break "seven or more cards in hand", but it can make it true.
// So each read is widened to both directions unless the item's "if"
// holds now (condHolds, set by triggerAccessLocked for the outermost
// one). While it holds, an item that moves the fact only the safe way
// leaves it holding, whichever of the two comes first.
//
// Caller must hold g.mu.
func (g *Game) addPlayerReadsLocked(a *triggerAccess, t *StackItem, reads []FootprintPlayerRead) bool {
	for _, r := range reads {
		broken := lifeUp | lifeDown
		if a.condHolds {
			switch r.BrokenBy {
			case FootprintBrokenByRise:
				broken = lifeUp
			case FootprintBrokenByFall:
				broken = lifeDown
			case FootprintBrokenByEither:
			default:
				return false
			}
		}
		var into map[uuid.UUID]lifeDirection
		switch r.Fact {
		case FootprintLifeTotal:
			into = a.lifeReads
		case FootprintHandSize:
			into = a.handReads
		default:
			return false
		}
		switch r.Of {
		case FootprintYou:
			into[t.Controller] |= broken
		case FootprintThatPlayer:
			if t.Trigger == nil || t.Trigger.Event.Actor == uuid.Nil {
				return false
			}
			into[t.Trigger.Event.Actor] |= broken
		case FootprintOpponents, FootprintEachPlayer:
			for _, p := range g.Seats {
				if p != nil && !p.Eliminated && (r.Of == FootprintEachPlayer || p.ID != t.Controller) {
					into[p.ID] |= broken
				}
			}
		default:
			return false
		}
	}
	return true
}

// playerConditionSees reports whether what a does can change a player
// condition b reads: it moves the life total of a player b reads in a
// direction that could break the condition, or it draws for a player
// whose hand b reads, or moves a card between that hand and the
// battlefield (handMoves, #8572: Uro's land drop, a bounce land). A draw
// only raises a hand; a mill, a scry and a surveil move cards between a
// library and a graveyard, and an exile takes its target from the
// battlefield or a graveyard.
func playerConditionSees(a, b *triggerAccess) bool {
	for p, broken := range b.lifeReads {
		if a.life[p]&broken != 0 {
			return true
		}
	}
	for p, broken := range b.handReads {
		if a.draws[p] > 0 && broken&lifeUp != 0 || a.handMoves[p]&broken != 0 {
			return true
		}
	}
	return false
}

// triggerConditionHoldsLocked reports whether the item's row declares an
// intervening "if" (CatalogTriggerInterveningIf) that holds now. False
// when it declares none or the check cannot ask.
//
// Caller must hold g.mu.
func (g *Game) triggerConditionHoldsLocked(row TriggeredAbility, t *StackItem) bool {
	if CatalogTriggerInterveningIf == nil {
		return false
	}
	cond := CatalogTriggerInterveningIf(row)
	return cond != nil && cond(g, t)
}
