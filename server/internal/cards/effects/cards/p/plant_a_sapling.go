package cardsp

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Plant a Sapling // Fully-Grown Treefolk (Mystery Booster 2 playtest,
// #6479), a transform card.
//
// Front face, Sorcery {G}:
//
//	"Search your library for a basic land card, reveal it, put it into your
//	 hand, then shuffle this spell into its owner's library transformed.
//	 (For playtesting purposes, put it into its sleeve upside down.)"
//
// Back face, Creature — Treefolk {G}, */*:
//
//	"(You can't cast this face unless it's been transformed by the front
//	 face.)
//	 Fully-Grown Treefolk's power and toughness are each equal to the
//	 number of lands you control."
//
// The search is Lay of the Land's. Its tail puts the spell, still on the
// stack, into its owner's library (Beacon of Unrest's tuck), turns it back
// face up there for good (game.SleeveTransformedInLibraryForEffect: the
// sleeve is upside down, so the card shows Fully-Grown Treefolk in every
// zone from then on) and shuffles that library, even when the spell could
// not be put there (CR 701.24c). A card so transformed is cast as the
// Treefolk only, for {G}; the Treefolk is never cast otherwise, since the
// back face of a transform card is not offered from a hand (CR 712.11). Its
// power and toughness are a characteristic-defining ability (CR 604.3).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     plantASaplingOracleID,
		Name:         "Plant a Sapling",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{SearchesLibrary: true, Tutors: 1, TutorsLandToHand: 1},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.SearchLibrary{
				Player:    item.Controller,
				Predicate: effects.IsBasicLand,
				Dest:      game.ZoneHand,
				Limit:     1,
				Reveal:    true,
				Reason:    "Plant a Sapling — a basic land card",
				ThenTail:  ctx.ItemTail(plantASaplingTuck),
			}.Apply(ctx)
		},
	})
	effects.Register(effects.Spec{
		OracleID:     plantASaplingOracleID + "#1",
		Name:         "Fully-Grown Treefolk",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.LandsYouControlPT("Fully-Grown Treefolk's power and toughness are each equal to the number of lands you control."),
		},
	})
}

const plantASaplingOracleID = "9a847227-1b19-46a9-8f14-30b2eb0e78a4"

// plantASaplingTuck is "then shuffle this spell into its owner's library
// transformed", after the search. An on-disk key: never renamed, never
// reused.
var plantASaplingTuck = effects.CardTail("then/plant-a-sapling-tuck-transformed", func(ctx *effects.Context, _ game.TailOutcome) error {
	src := ctx.Source()
	owner := ctx.Controller()
	if c, ok := ctx.Game.LookupCardForEffect(src); ok && c.Owner != uuid.Nil {
		owner = c.Owner
	}
	return ctx.Game.TuckCardsToLibraryKeyedForEffect([]uuid.UUID{src}, game.TuckOptions{},
		game.KeyedTail{Ref: plantASaplingSleeve, Player: owner, Source: src})
})

// plantASaplingSleeve turns the tucked spell back face up in the library and
// shuffles that library. An on-disk key: never renamed, never reused.
var plantASaplingSleeve = game.RegisterTail("then/plant-a-sapling-sleeve-and-shuffle", func(g *game.Game, o game.TailOutcome) error {
	g.SleeveTransformedInLibraryForEffect(o.Tail.Source)
	return g.ShuffleLibraryForEffect(o.Tail.Player)
})
