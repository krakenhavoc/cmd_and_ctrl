package game

import (
	"errors"
	"strconv"

	"github.com/google/uuid"
)

// draw_from_anywhere.go — "You may draw cards from anywhere in your
// library. (You don't get to look at them or reorder them while doing
// so.)" (Heart of a Duelist, Mystery Booster 2 playtest, S82 #6479).
//
// Like River Song's draw from the bottom (draw_from_bottom.go) this is not
// a replacement: the draw still happens, as a draw, so every draw
// replacement has already had its window and EventDrawCard still fires.
// What changes is which card the draw takes. CR 121.1 has a player draw
// "the top card of their library" by default; under this static its
// controller names, for each individual draw (CR 121.2), the position of
// the card to take, counted from the top. They don't look: the question
// is a number from 1 (the top card, the default) to the library's size,
// asked on the existing pay_amount number prompt (choose_number.go) with
// nothing paid. The cards stay face down, so the prompt shows nothing
// hidden, to the drawer or to anyone else.
//
// # The shape
//
// The question is asked where a settled, uncancelled draw would take its
// card (settleResumedDrawLocked), so a "draw three" asks three times, one
// card at a time, and the rest of the instruction (its later draws, the
// riders of a modified draw, its "then") waits behind each answer exactly
// as it waits behind a dredge offer: the draw's frame is parked
// (DrawDone.Park, draw_done.go) and its ID rides the prompt's Carry, so a
// table waiting on the answer is a restore point and nothing new is
// written to a snapshot. The riders still owed on the card are put on the
// frame before it is parked, and run on the card the answer draws.
//
// Nobody is asked when there is no choice: a library of one card or
// none. Under River Song as well, the drawer must draw from the bottom
// and may draw from anywhere, and the bottom card satisfies both, so the
// draw takes the bottom card without asking.

// CatalogDrawsFromAnywhere reports whether a battlefield permanent with
// this catalog key lets its controller draw from anywhere in their
// library. Populated from effects.Spec.DrawsFromAnywhere. A nil hook finds
// none.
var CatalogDrawsFromAnywhere func(key string) bool

// drawPositionChosen is the answer: Carry[0] is the parked draw. An on-disk
// key: never renamed, never reused.
var drawPositionChosen NumberThen

func init() {
	drawPositionChosen = RegisterNumberThen("engine/draw-from-anywhere-position", drawPositionAnswered)
}

// drawsFromAnywhereSourceLocked returns a permanent `player` controls that
// lets them draw from anywhere in their library, or uuid.Nil.
//
// Caller must hold g.mu.
func (g *Game) drawsFromAnywhereSourceLocked(player uuid.UUID) uuid.UUID {
	if g.Battlefield == nil || CatalogDrawsFromAnywhere == nil || player == uuid.Nil {
		return uuid.Nil
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller != player {
			continue
		}
		if key := catalogAbilityKeyOf(c); key != "" && CatalogDrawsFromAnywhere(key) {
			return c.InstanceID
		}
	}
	return uuid.Nil
}

// askDrawPositionLocked asks the drawer of a settled draw which card it
// takes, when they may draw from anywhere and there is a choice. It parks
// the rest of the draw and reports true when it asked; the answer
// (drawPositionAnswered) draws the card and pays the rest.
//
// Caller must hold g.mu (write).
func (g *Game) askDrawPositionLocked(ev *ReplacementEvent) (bool, error) {
	p := g.playerByIDLocked(ev.DrawPlayer)
	if p == nil || p.Eliminated || p.Library == nil || p.Library.Size() < 2 {
		return false, nil
	}
	// Seam S8-10: a draw from another player's library takes its top
	// card; the position is a choice about the drawer's own library.
	if ev.DrawFrom != uuid.Nil && ev.DrawFrom != p.ID {
		return false, nil
	}
	source := g.drawsFromAnywhereSourceLocked(p.ID)
	if source == uuid.Nil || g.drawsFromBottomLocked(p.ID) {
		return false, nil
	}
	// One card per question (CR 121.2): a settled count above one keeps
	// the rest as the next individual draws.
	g.splitExpandedDrawLocked(ev)
	frame := newParkedDraw(ev)
	frame.riders = copyDrawAfterRuns(ev.drawAfter)
	id := DrawDone{frame: frame}.Park(g)
	size := p.Library.Size()
	return true, g.QueueChooseNumberForEffect(ChooseNumber{
		Chooser: p.ID, Source: source, Resource: PayResourceNone,
		Min: 1, Max: size, Goal: 1, Marks: []int{1, size}, Unit: PayAmountOther,
		Question: "Draw which card of your library? 1 is the top card, " + strconv.Itoa(size) + " the bottom one. You don't see them.",
		Branch:   NumberBranch{Then: drawPositionChosen, Carry: []uuid.UUID{id}},
	})
}

// drawPositionAnswered draws the card at the chosen position, runs the
// riders owed on it and pays the rest of the instruction. A chooser who
// left answers 1, the top card.
//
// Caller must hold g.mu (write).
func drawPositionAnswered(g *Game, r NumberAnswer) error {
	if len(r.Carry) == 0 {
		return nil
	}
	p := g.parkedDraws[r.Carry[0]]
	if p == nil {
		return nil
	}
	delete(g.parkedDraws, r.Carry[0])
	if len(g.parkedDraws) == 0 {
		g.parkedDraws = nil
	}
	drawer := p.drawer
	if drawer == uuid.Nil {
		drawer = p.actor
	}
	err := g.actuallyDrawCardFromLocked(drawer, uuid.Nil, max(r.Number, 1))
	if err != nil {
		if !errors.Is(err, ErrZoneEmpty) {
			return err
		}
		// Nothing was drawn: no rider has a card to look at, and the
		// instruction still finishes (settleResumedDrawLocked).
		p.riders = nil
	} else if drawn := g.DrawnThisTurn[drawer]; len(p.riders) > 0 && len(drawn) > 0 {
		p.riderCard = drawn[len(drawn)-1]
	}
	if len(p.riders) == 0 {
		p.riderCard = uuid.Nil
	}
	return g.payParkedDrawLocked(p)
}
