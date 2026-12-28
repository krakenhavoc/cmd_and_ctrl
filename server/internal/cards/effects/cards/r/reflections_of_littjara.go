package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Reflections of Littjara — Enchantment {4}{U}:
//
//	"As this enchantment enters, choose a creature type.
//	 Whenever you cast a spell of the chosen type, copy that spell. (A
//	 copy of a permanent spell becomes a token.)"
//
// The type is a CR 614.12 as-enters choice stamped on the permanent
// (Card.NamedTribe, Banner of Kinship's shape). The cast trigger is
// Echoes of Eternity's: a CopySpell of the spell that triggered it. The
// card doesn't say new targets may be chosen, so the copy keeps the
// spell's (CR 707.10, CR 707.10c). "A spell of the chosen
// type" is the creature type on the spell as cast, so a changeling and
// a kindred spell of the type count. The copy is not cast, so it does
// not trigger the Reflections again.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c3fdfb94-2d10-4743-864c-a59fdd57d8b7",
		Name:         "Reflections of Littjara",
		Completeness: effects.CompletenessFull,
		AsEnters: func(card *game.Card, ctx *effects.Context) error {
			effects.ChooseCreatureTypeTail(ctx.Game, card.Controller, card.InstanceID, "Reflections of Littjara — choose a creature type",
				game.KeyedTail{Ref: reflectionsOfLittjaraTypeChosen, Player: card.Controller, Source: card.InstanceID})
			return nil
		},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				if ev.Actor != source.Controller || source.NamedTribe == "" {
					return false
				}
				c, ok := g.LookupCardForEffect(ev.CardID)
				return ok && c.HasSubtype(source.NamedTribe)
			}, "Reflections of Littjara — copy that spell", func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				return effects.CopySpell{StackID: ctx.Trigger().Event.CardID, FromLastKnown: true}.Apply(ctx)
			}),
		},
	})
}

// reflectionsOfLittjaraTypeChosen stores the type on the enchantment (the
// tail's Source). An on-disk key.
var reflectionsOfLittjaraTypeChosen = effects.CreatureTypeChosen("then/reflections-of-littjara-type-chosen", func(ctx *effects.Context, t string, o game.TailOutcome) error {
	ctx.Game.SetNamedTribeForEffect(o.Tail.Source, t)
	return nil
})
