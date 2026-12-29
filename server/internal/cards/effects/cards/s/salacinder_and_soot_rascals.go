package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Salacinder and Soot, Rascals — Legendary Creature — Elemental {2}{U}{R}, 3/3
// (Year of Lorwyn Eclipsed, Arena Alchemy; #6479):
//
//	"Prowess, trample
//	 When Salacinder and Soot enters and whenever you cast an Elemental spell,
//	 choose one —
//	 • Conjure a card named Rite of Flame into your hand.
//	 • Conjure a card named Take Inventory into your hand."
//
// One modal triggered ability with two conditions (CR 700.2, 603.3c): the mode
// is chosen as it goes on the stack. "Elemental" is a word of the card's text.
//
// No simplification.
func init() {
	t := effects.WithOwnEntry(effects.OnAny([]game.EventKind{game.EventETB, game.EventCast},
		func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
			if ev.Kind == game.EventETB {
				return effects.Self(ev, source, lki, g)
			}
			if ev.Kind != game.EventCast || ev.Actor != source.Controller {
				return false
			}
			c, ok := g.LookupCardForEffect(ev.CardID)
			return ok && c.HasSubtype(source.TextSubtype("Elemental"))
		}, "Salacinder and Soot — choose one", func(*game.Game, *game.StackItem) error { return nil }))
	t.Modes = effects.ChooseOne(
		effects.ModeDoing("Conjure a card named Rite of Flame into your hand.", nil,
			func(_ *game.StackItem, ctx *effects.Context, _ int) error {
				return effects.CheckConjure("Salacinder and Soot, Rascals", effects.Conjure{Names: []string{"Rite of Flame"}, Zone: game.ZoneHand}).Apply(ctx)
			}),
		effects.ModeDoing("Conjure a card named Take Inventory into your hand.", nil,
			func(_ *game.StackItem, ctx *effects.Context, _ int) error {
				return effects.CheckConjure("Salacinder and Soot, Rascals", effects.Conjure{Names: []string{"Take Inventory"}, Zone: game.ZoneHand}).Apply(ctx)
			}),
	)
	effects.Register(effects.Spec{
		OracleID:        "58a1f533-5559-4897-9cbf-ff6066770330",
		Name:            "Salacinder and Soot, Rascals",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"prowess", "trample"},
		Triggered:       []game.TriggeredAbility{t},
	})
}
