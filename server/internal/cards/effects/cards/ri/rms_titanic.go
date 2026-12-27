package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// RMS Titanic — Legendary Artifact — Vehicle, {3}{R}:
//
//	"Flying, trample
//	 When RMS Titanic deals combat damage to a player, sacrifice it
//	 and create that many Treasure tokens.
//	 Crew 3"
//
// "That many" is the damage actually dealt — read off the event and
// captured by VALUE in Build, the same shape Old Gnawbone uses for
// its identical "create that many Treasures" clause. RMS Titanic
// adds one step ahead of the tokens: sacrificing itself, which is why
// it isn't just a call to Old Gnawbone's helper — the two bodies
// differ by more than a rename.
//
// Sacrificing first and then creating the tokens off the captured
// amount is safe even though the source is gone by the time the
// tokens appear: item.Controller is fixed at trigger creation and
// doesn't depend on the permanent still being on the battlefield.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "6754753d-790e-4a95-a150-76741c4a02d4",
		Name:            "RMS Titanic",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "trample"},
		Triggered: []game.TriggeredAbility{{
			Watches:     []game.EventKind{game.EventDealDamage},
			DamageWatch: game.DamageWatch{CombatOnly: true},
			AppliesTo:   effects.ThisDealtCombatDamageToAPlayer,
			Key:         "RMS Titanic — sacrifice it and create that many Treasure tokens",
			Build: func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) *game.StackItem {
				item := game.NewTriggeredItem(source, "RMS Titanic — sacrifice it and create that many Treasure tokens")
				item.Params.Amount = ev.Amount
				return item
			},
			Effect: rmsTitanicSacrificeAndTreasure,
		}},
		Activated: []effects.ActivatedAbility{{
			Label:   "Crew 3",
			Cost:    effects.CrewCost(3),
			Purpose: game.Purpose{Answers: game.AnswerAnimate},
			Effect:  effects.CrewEffect("RMS Titanic"),
		}},
	})
}

// rmsTitanicSacrificeAndTreasure is the trigger's Effect: sacrifice the
// source, then create as many Treasure tokens as it dealt combat
// damage, stamped onto item.Params.Amount by a fill-in Build when the
// trigger fired.
func rmsTitanicSacrificeAndTreasure(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	if err := (effects.SacrificePermanent{Target: item.SourceCardID}).Apply(ctx); err != nil {
		return err
	}
	return effects.CreateToken{Controller: item.Controller, Template: effects.TreasureToken(), N: item.Params.Amount}.Apply(ctx)
}
