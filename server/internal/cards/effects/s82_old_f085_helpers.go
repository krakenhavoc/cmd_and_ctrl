package effects

import (
	"sort"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f085_helpers.go — shared pieces for GAP7 batch f085, the Baldur's
// Gate Ambergris cards (S82, #6479).

// DiscardHandThenDraw is the yes of "you may discard your hand and draw N
// cards" (the Ambergris cycle): the whole hand goes first, then the cards are
// drawn (CR 608.2c). A hand with no cards in it may still be discarded, so a
// yes always draws.
func DiscardHandThenDraw(ctx *Context, player uuid.UUID, n int) error {
	if _, err := DiscardWholeHand(ctx.Game, player); err != nil {
		return err
	}
	return DrawCards{Player: player, N: n}.Apply(ctx)
}

// CardsDiscardedThisTurn is X in "the number of cards you've discarded this
// turn": every card `player` discarded since the turn began, by any means.
func CardsDiscardedThisTurn(ctx *Context, player uuid.UUID) int {
	return ctx.Game.TurnTallyFor(player).CardsDiscarded
}

// BoonCreatureSpellEntersWithCounters is a boon's one triggered ability, "When
// you cast a creature spell, that creature enters with an additional <counters>
// on it" (Arcane Archery): a cast trigger that marks the spell on the stack
// with one extra counter of each kind, WheneverYouCastThatEntersWithCounters'
// mark. The boon is EmblemSpec{Boon: true}, so it triggers once and is gone
// (ADR 0099 amendment 2026-11-24). The marks land only while the spell is
// still that object on the stack: a spell countered in response, or a copy,
// gets nothing (CR 400.7, CR 707.10).
func BoonCreatureSpellEntersWithCounters(name, label string, kinds ...string) game.TriggeredAbility {
	t := On(game.EventCast, YouCast(Creature()), label, func(g *game.Game, item *game.StackItem) error {
		for _, kind := range kinds {
			g.MarkSpellEntersWithCountersForEffect(item.Params.Object, game.PromisedCounter{
				Kind:       kind,
				Count:      1,
				Source:     item.SourceCardID,
				SourceName: name,
			})
		}
		return nil
	})
	t.Build = func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
		item := game.NewTriggeredItem(source, label)
		item.Params.Object = game.ObjectRef{ID: ev.CardID, Epoch: g.ObjectEpochForEffect(ev.CardID)}
		return item
	}
	return t
}

// MostPrevalentCreatureTypeInLibrary is "the most prevalent creature type in
// <player>'s library" (Favored Enemy): each card counts once for every
// creature type it has, a changeling for every type (CR 702.73a), and the type
// shared by the most cards wins. Types tied for most prevalent are settled by
// a draw from the keyed pick stream, as Faceless Agent's seek settles them. ""
// when the library holds no creature type.
func MostPrevalentCreatureTypeInLibrary(ctx *Context, player uuid.UUID) string {
	p := ctx.Game.PlayerByIDForEffect(player)
	if p == nil || p.Library == nil {
		return ""
	}
	counts := map[string]int{}
	best := 0
	for i := range p.Library.Cards {
		for _, t := range game.CreatureTypesOf(&p.Library.Cards[i]) {
			counts[t]++
			if counts[t] > best {
				best = counts[t]
			}
		}
	}
	if best == 0 {
		return ""
	}
	var tied []string
	for t, n := range counts {
		if n == best {
			tied = append(tied, t)
		}
	}
	sort.Strings(tied)
	if len(tied) == 1 {
		return tied[0]
	}
	return tied[ctx.Game.ChooseIndexAtRandomForEffect(RandomDraw(ctx), len(tied))]
}
