package cardsa

import (
	"slices"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Aether Searcher — Artifact Creature — Construct {7}, 6/4 (Conspiracy,
// #5557):
//
//	"Reveal this card as you draft it. Reveal the next card you draft and
//	 note its name.
//	 When this creature enters, you may search your hand and/or library
//	 for a card with a name noted as you drafted cards named Aether
//	 Searcher. You may cast it without paying its mana cost. If you search
//	 your library this way, shuffle."
//
// The draft-time line is C2's draft's (internal/draft, #6102, CR 905.2b).
// The enters trigger is Agency Outfitter's search shape: "search your
// library as well as your hand?" (the shuffle follows only a library
// search), then a pick of none or one card with a noted name from the
// hand and, if asked for, the library (CR 701.23b: you may fail to find).
// The card found is offered as a free cast during the resolution (CR
// 608.2g); a library card not cast goes back and is shuffled in with the
// search's shuffle. Outside a draft no name was noted and nothing is found
// (#5724's blank value).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "80ea63fd-691a-45ba-a4bf-862e5ec2922d",
		Name:         "Aether Searcher",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Aether Searcher — search your hand and/or library for a card with a noted name",
				func(g *game.Game, item *game.StackItem) error {
					return effects.MayChoice{
						Question: "Aether Searcher — search your library as well as your hand? (you shuffle if you do)",
						Then:     aetherSearcherLibrary,
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

// aetherSearcherLibrary is the "search your library too?" answer. An
// on-disk key.
var aetherSearcherLibrary = effects.MayAnswer("confirm/aether-searcher-library", func(ctx *effects.Context, r game.ConfirmAnswer) error {
	names := effects.DraftNotedNamesFor(ctx.Game, ctx.Controller(), "Aether Searcher")
	p := ctx.Game.PlayerByIDForEffect(ctx.Controller())
	if p == nil {
		return nil
	}
	zones := []*game.Zone{p.Hand}
	if r.Accepted {
		zones = append(zones, p.Library)
	}
	var cands []game.Card
	for _, z := range zones {
		if z == nil {
			continue
		}
		for _, c := range z.Cards {
			if slices.ContainsFunc(names, func(n string) bool { return game.HasName(c, n) }) {
				cands = append(cands, c)
			}
		}
	}
	if len(cands) == 0 {
		if r.Accepted {
			return ctx.Game.ShuffleLibraryForEffect(ctx.Controller())
		}
		return nil
	}
	word := ""
	if r.Accepted {
		word = "library"
	}
	ids := make([]uuid.UUID, 0, len(cands))
	for _, c := range cands {
		ids = append(ids, c.InstanceID)
	}
	ctx.Game.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:   ctx.Controller(),
		Source:    ctx.Source(),
		Question:  "Aether Searcher — choose a card with a noted name to cast without paying its mana cost",
		Cards:     ids,
		Min:       0,
		Max:       1,
		ThenKey:   aetherSearcherPick,
		CarryWord: word,
		Asked:     game.NewAskedItem(ctx.Item),
	})
	return nil
})

// aetherSearcherPick offers the found card's free cast; the search's
// shuffle follows it. An on-disk key.
var aetherSearcherPick = effects.AskedPick("choose-cards/aether-searcher-search", func(ctx *effects.Context, r game.CardsChosen) error {
	library := r.Word == "library"
	then := aetherSearcherDone
	if library {
		then = aetherSearcherShuffle
	}
	if len(r.Picked) == 0 {
		if library {
			return ctx.Game.ShuffleLibraryForEffect(ctx.Controller())
		}
		return nil
	}
	id := r.Picked[0]
	g := ctx.Game
	z := g.FindCardZoneForEffect(id)
	if z == nil {
		return nil
	}
	perm := g.FreeCastFromHandPermission(ctx.Controller(), ctx.Source(), "Aether Searcher")
	keyword := game.MayCastKeywordHandCast
	if z.Kind == game.ZoneLibrary {
		perm = g.FreeCastFromLibraryPermission(ctx.Controller(), ctx.Source(), "Aether Searcher")
		keyword = game.MayCastKeywordFreeCast
	}
	if !g.OfferResolutionCastForEffect(game.ResolutionCastOffer{
		Chooser: ctx.Controller(), Source: ctx.Source(),
		Reason:     "Aether Searcher — cast it without paying its mana cost",
		Cards:      []uuid.UUID{id},
		Permission: &perm,
		Keyword:    keyword,
		Then:       then,
	}) && library {
		return g.ShuffleLibraryForEffect(ctx.Controller())
	}
	return nil
})

// The rest of the resolution after the cast: the library search's shuffle,
// or nothing. On-disk keys.
var (
	aetherSearcherShuffle = game.RegisterChooseCardsThen("choose-cards/aether-searcher-shuffle", func(g *game.Game, r game.CardsChosen) error {
		return g.ShuffleLibraryForEffect(r.Chooser)
	})
	aetherSearcherDone = game.RegisterChooseCardsThen("choose-cards/aether-searcher-done", func(*game.Game, game.CardsChosen) error { return nil })
)
