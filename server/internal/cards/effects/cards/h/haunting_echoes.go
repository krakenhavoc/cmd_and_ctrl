package cardsh

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Haunting Echoes — Sorcery {3}{B}{B} (Magic 2011, S82 OLD gap batch c020,
// #5579):
//
//	"Exile all cards from target player's graveyard other than basic land
//	 cards. For each card exiled this way, search that player's library for all
//	 cards with the same name as that card and exile them. Then that player
//	 shuffles."
//
// Bojuka Bog's exile of a graveyard, minus the basic land cards, in one
// simultaneous move (ExileCardsThen). The search waits for it (CR 608.2c) and is
// one search over the names of every card that reached exile (Reap Intellect's
// union, "for each card" finding the same cards as one pass would): the caster
// searches the target's library only, may find none, some or all of the cards
// with those names, and exiles them; then that player's library is shuffled,
// also when nothing was exiled or found, as printed. A target that has gone makes
// the spell do nothing (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3abd345a-69a5-486e-ada9-dd1ca0decc28",
		Name:         "Haunting Echoes",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerGraveyard},
		Targets:      effects.TargetPlayer("target player"),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			victim := effects.TargetedPlayer(ctx)
			if victim == uuid.Nil {
				return nil
			}
			p := ctx.Game.PlayerByIDForEffect(victim)
			if p == nil || p.Graveyard == nil {
				return nil
			}
			var ids []uuid.UUID
			for _, c := range p.Graveyard.Cards {
				if !effects.IsBasicLand(c) {
					ids = append(ids, c.InstanceID)
				}
			}
			if len(ids) == 0 {
				return effects.ShuffleLibrary{Player: victim}.Apply(ctx)
			}
			return effects.ExileCardsThen(ctx, ids, hauntingEchoesSearch)
		},
	})
}

// hauntingEchoesSearch is the clause after the exile: the caster searches the
// target's library for the cards named like any card exiled this way and exiles
// them, then the library is shuffled. An on-disk key: never renamed, never
// reused.
var hauntingEchoesSearch = effects.GraveyardExileTail("graveyard-exile/haunting-echoes-search",
	func(ctx *effects.Context, exiled []uuid.UUID, _ map[uuid.UUID]bool) error {
		victim := effects.TargetedPlayer(ctx)
		if victim == uuid.Nil {
			return nil
		}
		var names []string
		for _, id := range exiled {
			if c, ok := ctx.Game.LookupCardForEffect(id); ok {
				names = append(names, effects.ExtractionNames(c)...)
			}
		}
		if len(names) == 0 {
			return effects.ShuffleLibrary{Player: victim}.Apply(ctx)
		}
		return effects.SearchLibrary{
			Player:       ctx.Controller(),
			LibraryOwner: victim,
			Predicate:    effects.SharesANameWith(names),
			Dest:         game.ZoneExile,
			Unbounded:    true,
			Shuffle:      true,
			Reason:       "Haunting Echoes — search their library for all cards with the same names as the exiled cards",
		}.Apply(ctx)
	})
