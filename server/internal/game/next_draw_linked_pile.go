package game

import (
	"math/rand/v2"

	"github.com/google/uuid"
)

// next_draw_linked_pile.go — S82 (#5458): Mangara's Tome.
//
//	"When this artifact enters, search your library for five cards, exile
//	 them in a face-down pile, and shuffle that pile. Then shuffle your
//	 library.
//	 {2}: The next time you would draw a card this turn, instead put the
//	 top card of the exiled pile into its owner's hand."
//
// # An ordered pile in a shared zone
//
// Exile is one zone, and a pile in it is the cards linked to one object
// (CR 406.6, 607.2a: Card.ExiledWith). Their relative order in the exile
// zone is the pile's order, top LAST, as a library's is: nothing reorders
// exile, a card leaving it does not move the others, and the order is part
// of every snapshot. ShuffleExiledWithForEffect randomizes that relative
// order in place (CR 701.24a, "a face-down pile of cards"), drawing from
// the game's keyed shuffle stream, so an undone shuffle redoes identically.
//
// # The one-shot draw replacement
//
// "The next time you would draw a card this turn, instead ..." is Urabrask's
// shape (next_draw_exile_top.go): a ScopedEffect record created by the
// resolving ability, ModNextDrawFromLinkedPile, naming the drawer and, in
// Objects[0], the object whose pile it reads, lasting until end of turn
// (CR 611.2a). Its replacement declares a DrawInstead, so applying it
// cancels that one draw (CR 614.6) and spends the record; once the window
// has settled the body puts the top card of the pile into its owner's
// hand. That is not a draw: no "whenever you draw" trigger sees it. A pile
// with nothing left in it puts nothing anywhere, and the draw is still
// replaced (CR 121.6a: nobody loses for drawing from an empty library,
// because nothing was drawn). Two activations make two records, and two
// draws are replaced. The pile is the object's: a Tome that left the
// battlefield and came back is a new object with no pile (CR 400.7).

// ModNextDrawFromLinkedPile is "the next time <Player> would draw a card
// this turn, instead put the top card of the pile exiled with
// <Objects[0]> into its owner's hand." One-use. An on-disk identity.
const ModNextDrawFromLinkedPile ModKind = "nextDrawFromLinkedPile"

var (
	nextDrawFromPileInstead DrawInsteadRef
	nextDrawFromPileDone    TailRef
)

// The keys are on-disk identities: never renamed, never reused.
func init() {
	nextDrawFromPileInstead = RegisterDrawInstead("engine/next-draw-from-linked-pile", nextDrawFromPileRun)
	nextDrawFromPileDone = RegisterTail("engine/next-draw-from-linked-pile-done", nextDrawExileTopPayDraw)
}

// NextDrawFromLinkedPileForEffect registers the replacement on `player`
// until end of turn: the next time they would draw a card this turn,
// instead the top card of the pile exiled with `pile` is put into its
// owner's hand. Reports whether a record was written.
//
// Caller must hold g.mu (write).
func (g *Game) NextDrawFromLinkedPileForEffect(source, player uuid.UUID, pile ObjectRef, label string) bool {
	if player == uuid.Nil || pile.ID == uuid.Nil {
		return false
	}
	return g.RegisterScopedRuleEffectForEffect(source, ScopeGame, player,
		[]Mod{{Kind: ModNextDrawFromLinkedPile, Player: player, Objects: []ObjectRef{pile}}}, g.UntilEndOfTurnDuration(), label)
}

// nextDrawFromPileAppliesLocked is the record's AppliesTo: a draw by the
// named player.
func nextDrawFromPileAppliesLocked(m Mod, ev *ReplacementEvent) bool {
	return ev.Kind == RepEventDraw && ev.DrawCount > 0 && m.Player != uuid.Nil && ev.DrawPlayer == m.Player && len(m.Objects) > 0
}

// applyNextDrawFromPileLocked runs as the record's replacement applies:
// the body's source is the pile's object (so the body knows which pile),
// and the record is spent.
//
// Caller must hold g.mu (write).
func (g *Game) applyNextDrawFromPileLocked(e ScopedEffect, m Mod, ev *ReplacementEvent) {
	if len(m.Objects) > 0 {
		ev.drawInstead.source = m.Objects[0].ID
		ev.drawInstead.epoch = m.Objects[0].Epoch
	}
	seq := e.Seq
	g.dropScopedEffectsLocked(func(_ int, x ScopedEffect) bool { return x.Seq == seq })
}

// nextDrawFromPileRun is the body: the top card of the pile goes to its
// owner's hand, then the draw's instruction goes on.
//
// Caller must hold g.mu (write).
func nextDrawFromPileRun(g *Game, drawer, source uuid.UUID, done DrawDone) error {
	pile := g.ExiledWithForEffect(PermissionCardRef{ID: source, Epoch: done.SourceEpoch(g)})
	if len(pile) == 0 {
		return done.Run(g)
	}
	top := pile[len(pile)-1]
	then := KeyedTail{Ref: nextDrawFromPileDone, Player: drawer, Carry: []uuid.UUID{done.Park(g)}}
	return g.routeCardKeyedLocked(zoneRoute{
		CardID:   top.InstanceID,
		Dst:      ZoneHand,
		DstOwner: top.Owner,
		Actor:    drawer,
		Source:   source,
	}, then)
}

// ShuffleExiledWithForEffect shuffles the pile of cards exiled with
// `source` (CR 701.24a): their relative order in the exile zone, which is
// the pile's order, is randomized from the game's keyed shuffle stream.
// Every other exiled card keeps its place.
//
// Caller must hold g.mu (write).
func (g *Game) ShuffleExiledWithForEffect(source PermissionCardRef, owner uuid.UUID) {
	if g.Exile == nil || source.ID == uuid.Nil {
		return
	}
	var slots []int
	for i := range g.Exile.Cards {
		if g.Exile.Cards[i].ExiledWith == source {
			slots = append(slots, i)
		}
	}
	if len(slots) < 2 {
		return
	}
	cards := make([]Card, len(slots))
	for i, s := range slots {
		cards[i] = g.Exile.Cards[s]
	}
	r := g.randForLocked(rngStream{kind: rngStreamShuffle, player: owner})
	shuffleCards(r, cards)
	// A fresh backing array: the old one is shared with undo snapshots.
	next := append([]Card(nil), g.Exile.Cards...)
	for i, s := range slots {
		next[s] = cards[i]
	}
	g.Exile.Cards = next
}

func shuffleCards(r *rand.Rand, cards []Card) {
	r.Shuffle(len(cards), func(i, j int) { cards[i], cards[j] = cards[j], cards[i] })
}
