package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Hunting Wilds — Sorcery {3}{G} (Commander 2018, S82 older-set gap c008, #5526):
//
//	"Kicker {3}{G}
//	 Search your library for up to two Forest cards, put them onto the battlefield
//	 tapped, then shuffle.
//	 If this spell was kicked, untap all Forests put onto the battlefield this way.
//	 They become 3/3 green creatures with haste that are still lands."
//
// Boundless Realms' search for up to two Forests onto the battlefield tapped. The
// kicked half is the search's keyed tail, told the cards actually found: it untaps
// them and gives each, pinned to the object that entered (CR 400.7), an indefinite
// effect that makes it a green 3/3 creature with haste in addition to being a land
// (layers 4, 5, 6 and 7b; CR 205.1b). "Forest" is a word of the spell's text.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:      "e9bc324e-c200-45ef-8b9b-52a61d0f7374",
		Name:          "Hunting Wilds",
		Completeness:  effects.CompletenessFull,
		Purpose:       game.Purpose{SearchesLibrary: true, Tutors: 1},
		OptionalCosts: []game.AdditionalCost{effects.Kicker("{3}{G}")},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			forest := ctx.TextSubtype("Forest")
			// Whether the spell was kicked is read now, while it is still on the
			// stack, and rides the tail as its N.
			tail := ctx.ItemTail(huntingWildsKicked)
			if ctx.KickedWith("{3}{G}") {
				tail.N = 1
			}
			return effects.SearchLibrary{
				Player:        ctx.Controller(),
				Predicate:     func(c game.Card) bool { return c.IsLand() && c.HasSubtype(forest) },
				Dest:          game.ZoneBattlefield,
				Limit:         2,
				UpTo:          true,
				Shuffle:       true,
				TappedOnEntry: true,
				Reason:        "Hunting Wilds — up to two Forest cards, tapped",
				ThenTail:      tail,
			}.Apply(ctx)
		},
	})
}

// huntingWildsKicked is "If this spell was kicked, untap all Forests put onto the
// battlefield this way. They become 3/3 green creatures with haste that are still
// lands." An on-disk key: never renamed, never reused.
var huntingWildsKicked = effects.CardTail("then/old-c008-hunting-wilds-kicked", func(ctx *effects.Context, o game.TailOutcome) error {
	if o.Tail.N != 1 || len(o.IDs) == 0 {
		return nil
	}
	if err := effects.UntapEach(ctx, o.IDs); err != nil {
		return err
	}
	for _, id := range o.IDs {
		if err := (effects.ScopedEffectFor{
			Target: id,
			Mods: append([]game.Mod{
				game.AddTypesMod("Creature"),
				game.SetColorsMod(ctx.TextColors("G")...),
				game.AddKeywordsMod("haste"),
			}, game.SetBasePTMods(3, 3)...),
			Duration: ctx.Game.PinnedTo(game.IndefiniteDuration(), id),
			Label:    "Hunting Wilds — a 3/3 green creature with haste that is still a land",
		}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
})
