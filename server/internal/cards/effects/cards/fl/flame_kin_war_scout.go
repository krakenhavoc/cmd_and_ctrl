package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Flame-Kin War Scout — Creature — Elemental Scout {3}{R}, 2/4 (Dissension, S82
// OLD gap d071, #5598):
//
//	"When another creature enters, sacrifice this creature. If you do, this
//	 creature deals 4 damage to that creature."
//
// One trigger per creature that enters under any player's control (Mogg
// Bombers' AnotherCreatureEntered). It sacrifices the Scout while it is still
// the same permanent (CR 400.7) and only if that happened ("if you do", the
// SacrificePermanent.ThenTail) does the Scout, by last-known information, deal
// 4 damage to the creature that entered, if it is still on the battlefield
// (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b00171b4-d1be-47e9-9293-ea57092f196b",
		Name:         "Flame-Kin War Scout",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventETB, effects.AnotherCreatureEntered,
				"Flame-Kin War Scout — sacrifice it; if you do, it deals 4 damage to that creature",
				flameKinWarScoutTrigger),
		},
	})
}

func flameKinWarScoutTrigger(g *game.Game, item *game.StackItem) error {
	if !effects.SourceIsStillThisPermanent(g, item) {
		return nil
	}
	ctx := effects.NewContext(g, item)
	return effects.SacrificePermanent{Target: item.SourceCardID, ThenTail: ctx.ItemTail(flameKinWarScoutSacrificed)}.Apply(ctx)
}

var flameKinWarScoutSacrificed = effects.CardTail("then/s82-old-d071-flame-kin-war-scout-sacrificed", func(ctx *effects.Context, o game.TailOutcome) error {
	if !effects.OneWentThisWay(o) {
		return nil
	}
	entered := ctx.Trigger().Event.CardID
	if entered == [16]byte{} || !effects.OnBattlefield(ctx.Game, entered) {
		return nil
	}
	return effects.DealDamage{Source: ctx.Source(), Target: entered, Amount: 4}.Apply(ctx)
})
