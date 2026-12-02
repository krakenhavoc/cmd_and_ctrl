package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Miss Highwater — Legendary Creature — Demon Advisor {2}{B}{B}, 5/3
// (Mystery Booster Commander, S82 gap batch d126, #5460):
//
//	"Menace
//	 Whenever Miss Highwater deals combat damage to a player who doesn't
//	 have a contract counter, they may discard their hand. If they do,
//	 they draw seven cards and get a contract counter. For as long as they
//	 have a contract counter, when they lose the game, for each artifact
//	 and creature they controlled, create a token that's a copy of it."
//
// The damaged player decides (MayChoice addressed to them) and is the one
// who discards, draws and gets the counter; the contract is the #6123
// seam (WhenPlayerLosesWithCounter), a delayed trigger CR 603.7a creates on
// a yes and Miss Highwater's controller owns (CR 603.7d), which owes the
// source nothing. "Doesn't have a contract counter" is part of the trigger
// event, read as the damage is dealt (CR 603.2).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "75d7f864-1240-43f5-8dd5-a5f7577bfa5b",
		Name:            "Miss Highwater",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"menace"},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventDealDamage, effects.AllOf(effects.ThisDealtCombatDamageToAPlayer, damagedPlayerHasNoContractCounter),
				"Miss Highwater — the player may discard their hand; if they do, they draw seven cards and get a contract counter, and when they lose the game, copy their artifacts and creatures",
				func(g *game.Game, item *game.StackItem) error {
					return effects.MayChoice{
						Player:   item.Trigger.Event.Target,
						Question: "Miss Highwater — discard your hand? If you do, draw seven cards and get a contract counter.",
						YesLabel: "Discard and draw seven",
						NoLabel:  "Keep your hand",
						Then:     missHighwaterContract,
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

// damagedPlayerHasNoContractCounter is "a player who doesn't have a
// contract counter": the player the damage went to.
func damagedPlayerHasNoContractCounter(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
	p := g.PlayerByIDForEffect(ev.Target)
	return p != nil && p.Counters[game.CounterContract] == 0
}

// missHighwaterContract is the yes: the chooser (the damaged player)
// discards their hand, draws seven and gets a contract counter, and the
// delayed trigger is set. An on-disk key: never renamed, never reused.
var missHighwaterContract = effects.MayYes("confirm/miss-highwater-contract", func(ctx *effects.Context, r game.ConfirmAnswer) error {
	if _, err := effects.DiscardWholeHand(ctx.Game, r.Chooser); err != nil {
		return err
	}
	if err := (effects.DrawCards{Player: r.Chooser, N: 7}).Apply(ctx); err != nil {
		return err
	}
	if err := ctx.Game.AddPlayerCounterByForEffect(ctx.Controller(), r.Chooser, game.CounterContract, 1); err != nil {
		return err
	}
	return effects.WhenPlayerLosesWithCounter{
		Player:  r.Chooser,
		Counter: game.CounterContract,
		Label:   "Miss Highwater — a token copy of each artifact and creature they controlled",
		Body:    effects.TokenCopiesOfDepartedArtifactsAndCreaturesBody,
	}.Apply(ctx)
})
