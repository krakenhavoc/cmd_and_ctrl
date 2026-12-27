package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Bob the Claymore — Legendary Artifact — Equipment {3} (Unknown Event, S82 gap
// batch f052, #6479):
//
//	"Whenever equipped creature becomes blocked, each creature blocking it gets
//	 -5/-5 until end of turn.
//	 Whenever equipped creature deals combat damage to an opponent, you may
//	 search your library for a Praetor card, reveal it, and put it into your
//	 hand. Then shuffle.
//	 Equip {3}"
//
// Two triggers of the Equipment, each reading the creature it is attached to.
// The first lists the blockers as the ability resolves (Battle-Scarred Goblin's
// read) and gives each -5/-5 until end of turn, a one-shot effect locked to those
// creatures (CR 611.2c). The second is Rogue's Gloves' condition narrowed to a
// player who is not the Equipment's controller, with a "you may" (CR 603.5) and
// a revealed search to hand that shuffles, whether or not a card is taken
// (CR 701.23, 701.20a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2fc5369d-3a7e-4103-9513-26f6b13ae300",
		Name:         "Bob the Claymore",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBecomesBlocked, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return source != nil && source.IsAttachedTo(ev.CardID)
			}, "Bob the Claymore — each creature blocking it gets -5/-5 until end of turn",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					for _, id := range effects.BlockersOf(g, ctx.Trigger().Event.CardID) {
						if err := (effects.BoostUntilEOT{Target: id, Power: -5, Toughness: -5, Label: "Bob the Claymore — -5/-5"}).Apply(ctx.AsGroupMember()); err != nil {
							return err
						}
					}
					return nil
				}),
			effects.Optional(effects.OnCombatDamage(func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.AttachedCreatureDealtCombatDamageToPlayer(ev, source, g) && g.IsOpponent(source.Controller, ev.Target)
			}, "Bob the Claymore — search your library for a Praetor card, reveal it, put it into your hand, then shuffle",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					return effects.SearchLibrary{
						Player:    ctx.Controller(),
						Predicate: func(c game.Card) bool { return c.HasSubtypeWord("Praetor") },
						Dest:      game.ZoneHand,
						Limit:     1,
						Reveal:    true,
						Shuffle:   true,
						Reason:    "Bob the Claymore — a Praetor card",
						Source:    ctx.Source(),
					}.Apply(ctx)
				}), "Bob the Claymore — search for a Praetor card?"),
		},
		Activated: []effects.ActivatedAbility{effects.EquipAbility("{3}")},
	})
}
