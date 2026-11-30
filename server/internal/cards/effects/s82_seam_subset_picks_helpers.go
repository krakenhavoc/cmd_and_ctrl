package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam_subset_picks_helpers.go — the S82 "subset picks" group (#5458):
// a pick restricted to the cards just drawn, and a random exile from a set
// of looked-at cards. Both are compositions of engine doors that exist:
//
//   - "Draw N cards, then discard one of them" is Soldevi Sage's keyed
//     choose-cards pick over the hand's new cards (oldB814DiscardOneOfThem),
//     generalised over N.
//   - "Look at the top N cards of your library. Exile K of them at random,
//     then put the rest on top of your library in any order" chooses the K
//     with ChooseAtRandomForEffect (the persisted pick stream, #744), exiles
//     them as one keyed move, and only then asks for the order of what is
//     left on top (the look_at_top prompt, LookAtTopKeyedForEffect).

// S82SeamSubsetDrawThenDiscardOneOfThem is "Draw n cards, then discard one
// of them": the controller draws n, then discards one of the cards drawn
// this way (CR 608.2c: not a card that was already in the hand), through
// the one discard path. A draw cut short by an empty library leaves fewer
// to choose from; none drawn asks nothing.
func S82SeamSubsetDrawThenDiscardOneOfThem(n int, question string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		player := item.Controller
		p := g.PlayerByIDForEffect(player)
		if p == nil || p.Hand == nil {
			return nil
		}
		before := map[uuid.UUID]bool{}
		for _, c := range p.Hand.Cards {
			before[c.InstanceID] = true
		}
		if err := g.DrawNForEffect(player, n); err != nil {
			return err
		}
		var drawn []uuid.UUID
		for _, c := range p.Hand.Cards {
			if !before[c.InstanceID] {
				drawn = append(drawn, c.InstanceID)
			}
		}
		if len(drawn) == 0 {
			return nil
		}
		g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
			Chooser:  player,
			Source:   item.SourceCardID,
			Question: question,
			Cards:    drawn,
			Min:      1,
			Max:      1,
			LiveZone: game.ZoneHand,
			ThenKey:  oldB814DiscardOneOfThem,
		})
		return nil
	}
}

// S82SeamSubsetLookExileAtRandom is "Look at the top N cards of your
// library. Exile Exile of them at random, then put the rest on top of your
// library in any order" (Orcish Librarian). A library shorter than N shows
// what it has, and fewer than Exile cards are all exiled.
type S82SeamSubsetLookExileAtRandom struct {
	N, Exile int
}

// Apply looks, picks at random, exiles, and leaves the order prompt to the
// exile's continuation, so the rest is ordered only once the exile settled.
func (l S82SeamSubsetLookExileAtRandom) Apply(ctx *Context) error {
	player := ctx.Controller()
	g := ctx.Game
	ids := g.LookAtTopOfLibraryForEffect(player, l.N)
	if len(ids) == 0 {
		return nil
	}
	picked := g.ChooseAtRandomForEffect(game.RandomDraw{Player: player, Source: ctx.Source()}, ids, min(l.Exile, len(ids)))
	chosen := map[uuid.UUID]bool{}
	for _, id := range picked {
		chosen[id] = true
	}
	var rest []uuid.UUID
	for _, id := range ids {
		if !chosen[id] {
			rest = append(rest, id)
		}
	}
	return g.ExileCardsKeyedForEffect(picked, game.KeyedTail{
		Ref: s82SeamSubsetPutTheRestBack, Player: player, Source: ctx.Source(), Carry: rest,
	})
}

// s82SeamSubsetPutTheRestBack is "then put the rest on top of your library
// in any order": the look-at prompt over the rest, which are the top of the
// library once the exile has settled. Only the ones still in the library
// count. An on-disk key: never renamed, never reused.
var s82SeamSubsetPutTheRestBack = game.RegisterTail("s82-seam-subset/put-the-rest-back-in-any-order", func(g *game.Game, o game.TailOutcome) error {
	p := g.PlayerByIDForEffect(o.Tail.Player)
	if p == nil || p.Library == nil {
		return nil
	}
	n := 0
	for _, id := range o.Tail.Carry {
		if p.Library.Contains(id) {
			n++
		}
	}
	if n == 0 {
		return nil
	}
	g.LookAtTopKeyedForEffect(o.Tail.Player, o.Tail.Source, n, game.KeyedTail{})
	return nil
})
