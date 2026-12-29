package cardsx

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Zimone the Calculating // Simple Subtraction — Legendary Creature — Human
// Warlock {U}{B}, -1/4 // Instant {1}{U} (preparation card, CR 722; S8-27,
// #6479):
//
//	"Zimone assigns combat damage as though her power were positive.
//	 Whenever one or more cards are put into your graveyard from your
//	 library, Zimone becomes prepared."
//
//	Simple Subtraction — "Target creature perpetually gets -3/-0."
//
// The damage rule is Loot, the Anomaly's Characteristic.DamageAsPositivePower
// (the absolute value of a negative power; a positive power is unchanged).
// The prepare trigger is Devourer of Memory's library-to-graveyard watcher,
// batched so a mill of several cards is one trigger (CR 603.2c); becoming
// prepared is the engine's (CR 722.3a, game/prepare.go), and a Zimone that is
// already prepared stays as she is. The prepare spell is face 1, cast as a
// copy from exile (CR 722.3c); its -3/-0 is a perpetual change (S7-04).
func init() {
	const id = "ab9080eb-3706-41ac-8b4e-65d082e66c8d"
	effects.Register(effects.Spec{
		OracleID:     id,
		Name:         "Zimone the Calculating",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{{
			Layer: game.Layer6Ability,
			Label: "Zimone assigns combat damage as though her power were positive.",
			AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return target.InstanceID == source.InstanceID
			},
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
				c.DamageAsPositivePower = true
			},
		}},
		Triggered: []game.TriggeredAbility{
			effects.GraveyardMovesOnly(effects.OncePerBatch(effects.OnAny(effects.LibraryToGraveyardKinds, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.CardPutIntoYourGraveyardFromYourLibrary(ev, source, g, func(game.Card) bool { return true })
			}, "Zimone the Calculating — becomes prepared",
				func(g *game.Game, item *game.StackItem) error {
					return effects.BecomePrepared{Target: item.SourceCardID}.Apply(effects.NewContext(g, item))
				}))),
		},
	})
	effects.Register(effects.Spec{
		OracleID:     id + "#1",
		Name:         "Simple Subtraction",
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature"),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.PerpetuallyModify{Target: 0, Mods: []game.Mod{game.ModifyPTMod(-3, 0)}}.Apply(ctx)
		},
	})
}
