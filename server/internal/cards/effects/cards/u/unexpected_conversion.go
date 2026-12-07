package cardsu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Unexpected Conversion — Sorcery {2}{U} (Alchemy: Innistrad, S82 GAP8 g059,
// seam S8-33, #6479):
//
//	"Draw two cards. Then you may exile an instant or sorcery card from your
//	 hand. If you do, search your hand and library for any number of cards
//	 with the same name, exile them, then shuffle. Seek an instant or sorcery
//	 card for each card exiled from your hand this way."
//
// The caster draws two, then answers an up-to-one pick of the instant and
// sorcery cards in their hand. A card that really reached exile is "if you
// do": the search is the hand-and-library search (AlsoHand with BothZones,
// both zones named, no zone question, the library always shuffled) for any
// number of cards with that name, exiled. "Each card exiled from your hand
// this way" counts the first card and every found card that left the hand
// for exile; the caster seeks that many instant or sorcery cards. Declining
// the first exile ends the spell after the draw.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "071fc287-c492-469c-8146-0570565231f2",
		Name:         "Unexpected Conversion",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 2},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			you := ctx.Controller()
			if err := (effects.DrawCards{Player: you, N: 2}).Apply(ctx); err != nil {
				return err
			}
			var cands []uuid.UUID
			if p := ctx.Game.PlayerByIDForEffect(you); p != nil && p.Hand != nil {
				for _, c := range p.Hand.Cards {
					if c.IsInstant() || c.IsSorcery() {
						cands = append(cands, c.InstanceID)
					}
				}
			}
			if len(cands) == 0 {
				return nil
			}
			ctx.Game.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
				Chooser:  you,
				Source:   ctx.Source(),
				Question: "Unexpected Conversion — you may exile an instant or sorcery card from your hand",
				Cards:    cands,
				Min:      0,
				Max:      1,
				LiveZone: game.ZoneHand,
				ThenKey:  unexpectedConversionExile,
			})
			return nil
		},
	})
}

var (
	// unexpectedConversionExile exiles the chosen card. An on-disk key:
	// never renamed, never reused.
	unexpectedConversionExile = game.RegisterChooseCardsThen("choose-cards/s82-gap8-g059-unexpected-conversion-exile", func(g *game.Game, r game.CardsChosen) error {
		if len(r.Picked) != 1 {
			return nil
		}
		return g.ExileCardKeyedForEffect(r.Picked[0], game.KeyedTail{Ref: unexpectedConversionSearch, Player: r.Chooser, Source: r.Source})
	})

	// unexpectedConversionSearch is "If you do, search your hand and library
	// for any number of cards with the same name, exile them, then shuffle."
	// An on-disk key: never renamed, never reused.
	unexpectedConversionSearch = effects.CardTail("then/s82-gap8-g059-unexpected-conversion-search", func(ctx *effects.Context, o game.TailOutcome) error {
		if len(o.IDs) != 1 {
			return nil
		}
		card, ok := ctx.Game.LookupCardForEffect(o.IDs[0])
		if !ok {
			return nil
		}
		name := card.Name
		return effects.SearchLibrary{
			Player:    o.Tail.Player,
			Predicate: func(c game.Card) bool { return game.CardNameMatches(c, name) },
			Dest:      game.ZoneExile,
			Unbounded: true,
			AlsoHand:  true,
			BothZones: true,
			Shuffle:   true,
			Reason:    "Unexpected Conversion — search your hand and library for any number of cards named " + name,
			ThenTail:  game.KeyedTail{Ref: unexpectedConversionSeek, Player: o.Tail.Player, Source: o.Tail.Source},
		}.Apply(ctx)
	})

	// unexpectedConversionSeek is "Seek an instant or sorcery card for each
	// card exiled from your hand this way": the first card, plus every found
	// card that left the hand for exile. An on-disk key: never renamed, never
	// reused.
	unexpectedConversionSeek = effects.CardTail("then/s82-gap8-g059-unexpected-conversion-seek", func(ctx *effects.Context, o game.TailOutcome) error {
		found := map[uuid.UUID]bool{}
		for _, id := range o.IDs {
			found[id] = true
		}
		n := 1
		for _, ev := range ctx.Game.EventsThisTurn() {
			if ev.Kind == game.EventZoneMove && found[ev.CardID] && ev.OldZone == game.ZoneHand && ev.NewZone == game.ZoneExile {
				n++
				delete(found, ev.CardID)
			}
		}
		return effects.Seek{Player: o.Tail.Player, N: n, Match: func(c game.Card) bool { return c.IsInstant() || c.IsSorcery() }}.Apply(ctx)
	})
)
