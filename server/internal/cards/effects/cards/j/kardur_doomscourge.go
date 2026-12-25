package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Kardur, Doomscourge — Legendary Creature — Demon Berserker, {2}{B}{R}, 4/3:
//
//	"When Kardur enters, until your next turn, creatures your
//	 opponents control attack each combat if able and attack a
//	 player other than you if able.
//	 Whenever an attacking creature dies, each opponent loses 1 life
//	 and you gain 1 life."
//
// #1599: the ETB half is The Akroan War's chapter II shape —
// OpponentsCreaturesAttackIfAble with OtherThanYou set (CR 701.15b's
// second requirement, "a player other than you"), for
// DurationUntilYourNextTurn. It is a requirement, not a
// characteristic change, so CR 611.2c does not lock the affected set:
// a creature an opponent casts during that turn cycle has to attack
// too, and the engine judges it with every other requirement at the
// table.
//
// #1661: the drain is diedWhileAttacking — the dying creature's
// attack as it last existed, carried on its leaves-the-battlefield
// event (CR 603.10a), because the exit has already cleared it from
// the card. ANY attacking creature: an opponent's creature Kardur
// forced in, your own, and Kardur himself if he dies attacking (the
// LTB harvest reads his own event the same way). A blocker dying is
// not an attacking creature dying, and nor is a creature that was
// removed from combat before it died.
//
// #8291: the enter trigger is CR 701.15b's two goad requirements on
// every creature its controller's opponents control, until that
// player's next turn, so the card declares Purpose.GoadsOpponents and
// the bot prices the cast by the attacks it turns away (#7154), not as a
// bare 4/3. The declaration only says so; the requirement above does it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "bc14356c-3a1a-47af-9a6e-2b449de0331f",
		Name:         "Kardur, Doomscourge",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{GoadsOpponents: true},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Kardur, Doomscourge — creatures your opponents control attack each combat if able and attack a player other than you if able",
				kardurDoomscourgeRequirement),
			effects.On(game.EventLTB, func(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
				_, ok := effects.DiedWhileAttacking(ev, g)
				return ok
			}, "Kardur, Doomscourge — each opponent loses 1 life, you gain 1 life", effects.Do(effects.EachOpponentLosesLife{N: 1}, effects.GainLife{Amount: 1})),
		},
	})
}

func kardurDoomscourgeRequirement(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	return effects.OpponentsCreaturesAttackIfAble{
		OtherThanYou: true,
		Duration:     effects.DurationUntilYourNextTurn(ctx, item.Controller),
		Label:        "Kardur, Doomscourge — creatures your opponents control attack each combat if able and attack a player other than you if able",
	}.Apply(ctx)
}
