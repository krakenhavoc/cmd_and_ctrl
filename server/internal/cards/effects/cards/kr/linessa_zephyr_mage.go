package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Linessa, Zephyr Mage — Legendary Creature — Human Wizard {3}{U}, 3/3
// (Future Sight, S82, #5594):
//
//	"{X}{U}{U}, {T}: Return target creature with mana value X to its owner's
//	 hand.
//	 Grandeur — Discard another card named Linessa, Zephyr Mage: Target player
//	 returns a creature they control to its owner's hand, then repeats this
//	 process for an artifact, an enchantment, and a land."
//
// The first row announces X and its target clause is bound to it
// (WithManaValueEqualsX, Rydia's shape). Grandeur is Oriss's cost shape with a
// targeted player, who then makes up to four picks of their own permanents in
// the printed order (OldD088LinessaGrandeur).
//
// No simplification.
// linessaPick and linessaNext are grandeur's registered continuations; each
// hands on to the other, so they are assigned in init, not at declaration (Go
// refuses an initialization cycle). On-disk keys: never renamed, never reused.
var (
	linessaPick game.ChooseCardsThen
	linessaNext game.TailRef
)

func init() {
	const name = "Linessa, Zephyr Mage"
	linessaPick = game.RegisterChooseCardsThen("choose-cards/old-d088-linessa", func(g *game.Game, r game.CardsChosen) error {
		return effects.OldD088LinessaPicked(g, r, linessaNext)
	})
	linessaNext = game.RegisterTail("old-d088/linessa-next", func(g *game.Game, o game.TailOutcome) error {
		return effects.OldD088LinessaStage(g, o.Tail.Source, o.Tail.Player, o.Tail.N, linessaPick)
	})
	effects.Register(effects.Spec{
		OracleID:     "64337db7-a66b-42c5-89fd-c9dfc203c0dd",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{X}{U}{U}, {T}: Return target creature with mana value X to its owner's hand.",
				Purpose: game.Purpose{RemovesByBounce: true},
				Cost:    effects.Plus(effects.ManaCost("{X}{U}{U}"), effects.TapCost()),
				Targets: effects.TargetCreature("target creature with mana value X").WithManaValueEqualsX(),
				Effect:  effects.BounceTheTargetToHand,
			},
			{
				Label:   "Grandeur — Discard another card named Linessa, Zephyr Mage: Target player returns a creature they control to its owner's hand, then repeats this process for an artifact, an enchantment, and a land.",
				Cost:    effects.DiscardCardsMatching(1, "another card named "+name, func(c game.Card) bool { return c.Name == name }),
				Targets: effects.TargetPlayer("target player"),
				Effect:  effects.OldD088LinessaGrandeur(linessaPick),
			},
		},
	})
}
