package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Teacher's Pet — Creature — Cat Bird Scientist {1}{W}, 2/1 (Unstable,
// #6479 f155):
//
//	"{2}{W}, Sacrifice this creature: Search your library for a card with
//	 augment, combine it with target host you control, then shuffle."
//
// The host is chosen as the ability goes on the stack. As it resolves the
// library is searched for an augment card, which is combined with the host
// (game/augment.go; the found card passes through the hand, which nothing
// observes), and the library is shuffled. A host that is no longer a legal
// target means the whole ability does nothing (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e2794c12-c375-4e95-94ad-51901499c35f",
		Name:         "Teacher's Pet",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}{W}, Sacrifice this creature: Search your library for a card with augment, combine it with target host you control, then shuffle.",
			Cost:    effects.Plus(effects.ManaCost("{2}{W}"), effects.SacrificeThis()),
			Targets: effects.TargetCreature("target host you control", effects.IsHost(), effects.YouControl()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				return effects.SearchLibrary{
					Player:    ctx.Controller(),
					Predicate: func(c game.Card) bool { return effects.F155HostOrHasAugment(c) && !c.HasSupertype(game.HostSupertype) },
					Dest:      game.ZoneHand,
					Limit:     1,
					Shuffle:   true,
					Reason:    "Teacher's Pet — a card with augment",
					ThenTail:  ctx.ItemTail(effects.F155ThenCombineFoundAugment),
				}.Apply(ctx)
			},
		}},
	})
}
