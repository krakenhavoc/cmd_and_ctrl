package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// footprint_players.go — an intervening "if" that reads a life total or
// a hand size (#7660, ADR 0018's #7660 amendment).
//
// CondBoard's test may not read either, because the trigger-order check
// takes a life gain or a draw to change no board condition: Convalescent
// Care's "if you have 5 or less life" beside a life gain skipped its
// order prompt, and lost the trigger. Such a condition is a CondPlayers,
// which declares whose life or hand it reads and which way it has to
// move to break the condition:
//
//	CondPlayers{
//		Name:  "you have 5 or less life",
//		Reads: PlayerReads{LifeAtMost(game.FootprintYou)},
//		Test:  func(ctx *Context) bool { … },
//	}
//
// TestBoardConditionsReadNoLifeTotalOrHand scans every condition and
// fails on one that reads a life total or a hand without declaring it.

// PlayerReads are the life totals and hand sizes a condition reads.
type PlayerReads []game.FootprintPlayerRead

// LifeAtMost is a read broken only by a life total going up: "you have 5
// or less life", and the opponents' side of "you have more life than an
// opponent".
func LifeAtMost(of game.FootprintPlayers) game.FootprintPlayerRead {
	return game.FootprintPlayerRead{Fact: game.FootprintLifeTotal, Of: of, BrokenBy: game.FootprintBrokenByRise}
}

// LifeAtLeast is a read broken only by a life total going down: "your
// life total is greater than your starting life total".
func LifeAtLeast(of game.FootprintPlayers) game.FootprintPlayerRead {
	return game.FootprintPlayerRead{Fact: game.FootprintLifeTotal, Of: of, BrokenBy: game.FootprintBrokenByFall}
}

// LifeAny is a read any change to a life total could break: "you have
// exactly 1 life", or a count.
func LifeAny(of game.FootprintPlayers) game.FootprintPlayerRead {
	return game.FootprintPlayerRead{Fact: game.FootprintLifeTotal, Of: of}
}

// HandAtMost is a read broken only by a hand growing: "you have no cards
// in hand".
func HandAtMost(of game.FootprintPlayers) game.FootprintPlayerRead {
	return game.FootprintPlayerRead{Fact: game.FootprintHandSize, Of: of, BrokenBy: game.FootprintBrokenByRise}
}

// HandAtLeast is a read broken only by a hand shrinking: "you have seven
// or more cards in hand".
func HandAtLeast(of game.FootprintPlayers) game.FootprintPlayerRead {
	return game.FootprintPlayerRead{Fact: game.FootprintHandSize, Of: of, BrokenBy: game.FootprintBrokenByFall}
}

// HandAny is a read any change to a hand could break: "a player has more
// cards in hand than each other player", or a count.
func HandAny(of game.FootprintPlayers) game.FootprintPlayerRead {
	return game.FootprintPlayerRead{Fact: game.FootprintHandSize, Of: of}
}

// CondPlayers is an intervening "if" about players' life totals or hand
// sizes. Test may read only what Reads declares, the item's controller,
// source and triggering event, and this turn's event log; with Board
// set, what a CondBoard's test may read too.
type CondPlayers struct {
	// Name says what it checks, for a reader of the card file.
	Name  string
	Reads PlayerReads
	// Board marks a condition that also reads the battlefield, or the
	// cards in a graveyard: any card that changes zones conflicts too.
	Board bool
	Test  func(ctx *Context) bool
}

func (c CondPlayers) Holds(ctx *Context) bool { return c.Test != nil && c.Test(ctx) }

func (c CondPlayers) Condition() (game.FootprintStep, bool) {
	s := CondStep(game.FootprintCondPlayers, 0)
	if c.Board {
		s.Cond = game.FootprintCondBoard
	}
	s.PlayerReads = c.Reads
	return s, c.Test != nil && len(c.Reads) > 0
}

// InterveningIfPlayers is InterveningIfYou for a test that reads a life
// total or a hand size: `reads` declares whose, and which way it has to
// move to break the condition.
func InterveningIfPlayers(name string, reads PlayerReads, test func(g *game.Game, you uuid.UUID) bool, t game.TriggeredAbility) game.TriggeredAbility {
	return interveningIfYou(CondPlayers{Name: name, Reads: reads, Test: func(ctx *Context) bool {
		return test(ctx.Game, ctx.Controller())
	}}, test, t)
}
