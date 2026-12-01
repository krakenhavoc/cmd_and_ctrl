package cardsp

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Phyrexian Portal — Artifact {3} (Alliances, #5634):
//
//	"{3}: If your library has ten or more cards in it, target opponent
//	 looks at the top ten cards of your library and separates them into
//	 two face-down piles. Exile one of those piles. Search the other pile
//	 for a card, put it into your hand, then shuffle the rest of that pile
//	 into your library."
//
// The library count is checked as the ability resolves. The opponent alone
// looks at the ten (CR 701.20e) and splits them into two face-down piles
// (CR 700.3; PileSplit.Hidden, #5458): nothing is revealed and the
// controller picks the pile to exile without seeing either. The exiled pile
// goes face up into exile (CR 406.3). The controller then looks through the
// other pile, which is still on top of the library (CR 700.3c), takes one
// card of it into their hand (a pile searched "for a card" names no
// quality, so a card must be found when there is one), and shuffles their
// library, which is where the rest of that pile already is.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1a3ce329-ee48-4abc-b820-b43e9e68eae9",
		Name:         "Phyrexian Portal",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{3}: If your library has ten or more cards in it, target opponent looks at the top ten cards of your library and separates them into two face-down piles. Exile one of those piles. Search the other pile for a card, put it into your hand, then shuffle the rest of that pile into your library.",
			Purpose: game.Purpose{Tutors: 1},
			Cost:    effects.ManaCost("{3}"),
			Targets: effects.TargetPlayer("target opponent", effects.Opponent()),
			Effect:  phyrexianPortal,
		}},
	})
}

func phyrexianPortal(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	opp, ok := effects.FirstLegalPlayerTarget(ctx)
	if !ok {
		return nil
	}
	me := ctx.Controller()
	p := g.PlayerByIDForEffect(me)
	if p == nil || p.Library == nil || p.Library.Size() < 10 {
		return nil
	}
	looked := g.LookAtTopOfPlayersLibraryForEffect(opp, me, 10)
	return effects.PileSplit{
		Splitter:      opp,
		Chooser:       me,
		Owner:         me,
		SplitQuestion: "Phyrexian Portal — separate the top ten cards of their library into two face-down piles",
		PickQuestion:  "Phyrexian Portal — exile one of those face-down piles",
		Cards:         looked,
		Hidden:        true,
		ThenTail:      ctx.Tail(phyrexianPortalExilePile),
	}.Apply(ctx)
}

// phyrexianPortalExilePile is the rest of the card once a pile is chosen:
// the chosen pile is exiled, and once that has settled the other pile is
// searched. An on-disk key: never renamed, never reused.
var phyrexianPortalExilePile = effects.PileTail("phyrexian-portal/exile-a-pile", func(ctx *effects.Context, taken, left []uuid.UUID, _ game.TailOutcome) error {
	return ctx.Game.ExileCardsKeyedForEffect(taken, game.KeyedTail{
		Ref: phyrexianPortalSearchPile, Player: ctx.Controller(), Source: ctx.Source(), Carry: left,
	})
})

// phyrexianPortalSearchPile is "Search the other pile for a card, put it
// into your hand, then shuffle the rest of that pile into your library":
// the controller looks at the pile (still the top of their library), takes
// one, and shuffles. An empty pile is only the shuffle. An on-disk key.
var phyrexianPortalSearchPile = game.RegisterTail("phyrexian-portal/search-the-other-pile", func(g *game.Game, o game.TailOutcome) error {
	me := o.Tail.Player
	p := g.PlayerByIDForEffect(me)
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
		return g.ShuffleLibraryForEffect(me)
	}
	pile := g.LookAtTopOfLibraryForEffect(me, n)
	return effects.TakeFromLibraryToHand{
		Player: me,
		Cards:  pile,
		Max:    1,
		Label:  "Phyrexian Portal — search the other pile for a card and put it into your hand",
		Key:    phyrexianPortalTakeThenShuffle,
	}.Apply(effects.NewContext(g, &game.StackItem{Controller: me, SourceCardID: o.Tail.Source}))
})

// phyrexianPortalTakeThenShuffle is the take's keyed rest: "then shuffle
// the rest of that pile into your library", which is already in it. An
// on-disk key.
var phyrexianPortalTakeThenShuffle = effects.RegisterTake("choose-cards/phyrexian-portal-take-then-shuffle",
	effects.TakeDef{Then: func(g *game.Game, res effects.TakeFromLibraryResult) error {
		return g.ShuffleLibraryForEffect(res.Player)
	}})
