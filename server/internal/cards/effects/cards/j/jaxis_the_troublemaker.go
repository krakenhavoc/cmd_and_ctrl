package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Jaxis, the Troublemaker — Legendary Creature — Human Warrior {3}{R}, 2/3:
//
//	"{R}, {T}, Discard a card: Create a token that's a copy of another
//	 target creature you control. It gains haste and "When this token
//	 dies, draw a card." Sacrifice it at the beginning of the next end
//	 step. Activate only as a sorcery.
//	 Blitz {1}{R}"
//
// Blitz (CR 702.152, #3772), and the same three riders printed on an
// activated ability: the token gets exactly what a blitzed creature
// gets, through game.ApplyBlitzRidersForEffect — haste and the shared
// draw bundle for as long as it is on the battlefield, and a delayed
// sacrifice at the next end step. They are the creation's tail, so a
// token that asks a question as it enters gets them too (#9428).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "764121bf-535d-40d0-ab9d-65486da31734",
		Name:             "Jaxis, the Troublemaker",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Blitz("{1}{R}")},
		Activated: []effects.ActivatedAbility{{
			Label:        "{R}, {T}, Discard a card: Create a token that's a copy of another target creature you control. It gains haste and \"When this token dies, draw a card.\" Sacrifice it at the beginning of the next end step. Activate only as a sorcery.",
			Cost:         effects.Plus(effects.ManaCost("{R}"), effects.TapCost(), effects.DiscardACard()),
			Targets:      effects.Another(effects.TargetCreature("another target creature you control", effects.YouControl())),
			SorcerySpeed: true,
			Effect:       jaxisCopy,
		}},
	})
}

// jaxisCopy makes the copy and gives it the blitz riders.
func jaxisCopy(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetCard {
			continue
		}
		return effects.CreateTokenCopy{
			Controller: item.Controller, Copy: t.ID, N: 1, Then: ctx.ItemTail(jaxisRiders),
		}.Apply(ctx)
	}
	return nil
}

// jaxisRiders is "It gains haste and 'When this token dies, draw a card.'
// Sacrifice it at the beginning of the next end step." An on-disk key: never
// renamed, never reused.
var jaxisRiders = effects.CardTail("jaxis-the-troublemaker/blitz-the-copy", func(ctx *effects.Context, o game.TailOutcome) error {
	for _, tok := range o.IDs {
		ctx.Game.ApplyBlitzRidersForEffect(tok, o.Tail.Player, "Jaxis, the Troublemaker — sacrifice the token")
	}
	return nil
})
