package cardsdi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Dr. Julius Jumblemorph — {2}{G}{W} Legendary Creature 4/4 (Unstable "The
// List", GAP9 batch h004, #6479):
//
//	"Dr. Julius Jumblemorph is every creature type (even if this card isn't
//	 on the battlefield).
//	 Whenever a host you control enters, you may search your library and/or
//	 graveyard for a card with augment and combine it with that host. If you
//	 search your library this way, shuffle."
//
// The first sentence is Mistform Ultimus's, worded the same and built the
// same way: the every-creature-type characteristic in every zone (CR
// 205.3m), the engine's changeling reading. The trigger watches a host (a
// creature with the Host supertype, S7-09) entering under its controller's
// control. As it resolves the controller may search; the engine asks which of
// the two zones they search (the "and/or" search, ADR 0015's 2026-10-13
// amendment), offers the augment cards there (an augment card's incomplete
// ability, triggered or, since S8-24, activated), and shuffles the library if
// and only if it was searched. The card found stays where it was until it is
// combined with the host that entered (S8-24's combine, from a graveyard or,
// with game.CombineAugmentFromLibraryForEffect, a library): if that host has
// left or is no longer a host, nothing is combined (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "38f43685-7aab-4a0e-8a46-717632b50694",
		Name:            "Dr. Julius Jumblemorph",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{game.KeywordChangeling},
		Triggered: []game.TriggeredAbility{
			effects.Optional(effects.On(game.EventETB, drJuliusJumblemorphHostEntered,
				"Dr. Julius Jumblemorph — search your library and/or graveyard for a card with augment and combine it with that host",
				drJuliusJumblemorphSearch),
				"Dr. Julius Jumblemorph — search your library and/or graveyard for a card with augment?"),
		},
	})
}

// drJuliusJumblemorphHostEntered is "a host you control enters".
func drJuliusJumblemorphHostEntered(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && c.Controller == source.Controller && game.IsHostPtr(&c)
}

// drJuliusJumblemorphIsAugment is "a card with augment".
func drJuliusJumblemorphIsAugment(c game.Card) bool {
	return game.IsAugmentDef(game.CatalogLookup(game.BaseCatalogKey(game.CatalogKey(c))))
}

func drJuliusJumblemorphSearch(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	return g.SearchLibraryThenForEffect(game.SearchLibrarySpec{
		Player:        ctx.Controller(),
		Source:        ctx.Source(),
		Pred:          drJuliusJumblemorphIsAugment,
		Dest:          game.ZoneLibrary,
		HoldFound:     true,
		AlsoGraveyard: true,
		Shuffle:       true,
		Limit:         1,
		Reason:        "Dr. Julius Jumblemorph — search for a card with augment to combine with the host",
		ThenTail:      ctx.ItemTail(drJuliusJumblemorphCombine),
	})
}

// drJuliusJumblemorphCombine combines the card found with the host that
// entered. An on-disk key: never renamed, never reused.
var drJuliusJumblemorphCombine = effects.CardTail("then/dr-julius-jumblemorph-combine", func(ctx *effects.Context, o game.TailOutcome) error {
	item := ctx.Item
	if len(o.IDs) == 0 || item == nil || item.Trigger == nil {
		return nil
	}
	host, aug := item.Trigger.Event.CardID, o.IDs[0]
	if host == uuid.Nil {
		return nil
	}
	if !ctx.Game.CombineAugmentFromGraveyardForEffect(ctx.Controller(), aug, host) {
		ctx.Game.CombineAugmentFromLibraryForEffect(ctx.Controller(), aug, host)
	}
	return nil
})
