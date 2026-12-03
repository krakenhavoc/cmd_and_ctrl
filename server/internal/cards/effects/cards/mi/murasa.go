package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Murasa — Plane — Zendikar (Planechase Anthology, S82 gap7, #6479):
//
//	"Whenever a nontoken creature enters, its controller may search their library
//	 for a basic land card, put it onto the battlefield tapped, then shuffle.
//	 Whenever chaos ensues, target land becomes a 4/4 creature that's still a
//	 land."
//
// A plane (ADR 0216 §6). The search belongs to the entering creature's
// controller, not the planar controller: that player is read off the creature as
// it enters and carried on the item (Params.Player, CR 603.10), and is the one
// asked whether to search. The chaos ability (CR 311.7) is Woodwraith Corrupter's
// animation with no duration: the land is a 4/4 creature in addition to its other
// types for as long as it stays the same permanent (CR 611.2a, CR 205.1b).
//
// No simplification.
func init() {
	const enterKey = "Murasa — the creature's controller may search for a basic land card, put it onto the battlefield tapped, then shuffle"
	enteredCreature := func(ev game.Event, g *game.Game) (game.Card, bool) {
		if ev.Kind != game.EventETB {
			return game.Card{}, false
		}
		c, ok := g.LookupCardForEffect(ev.CardID)
		return c, ok && c.IsCreature() && !c.IsToken()
	}
	effects.Register(effects.Spec{
		OracleID:     "07cc253d-e23c-450c-bfaf-5cb6a3a588ce",
		Name:         "Murasa",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			{
				Watches: []game.EventKind{game.EventETB},
				Key:     enterKey,
				AppliesTo: func(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
					_, ok := enteredCreature(ev, g)
					return ok
				},
				Build: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
					c, ok := enteredCreature(ev, g)
					if !ok {
						return nil
					}
					item := game.NewTriggeredItem(source, enterKey)
					item.Params.Player = c.Controller
					return item
				},
				Effect: func(g *game.Game, item *game.StackItem) error {
					return effects.SearchLibrary{
						Player:        item.Params.Player,
						Predicate:     effects.IsBasicLand,
						Dest:          game.ZoneBattlefield,
						Limit:         1,
						Optional:      true,
						Shuffle:       true,
						TappedOnEntry: true,
						Reason:        "Murasa",
					}.Apply(effects.NewContext(g, item))
				},
			},
			effects.Targeting(effects.WheneverChaosEnsues("Murasa — target land becomes a 4/4 creature that's still a land",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					id, ok := effects.B16FirstLegalTargetCard(ctx)
					if !ok {
						return nil
					}
					land, ok := g.LookupCardForEffect(id)
					if !ok || !effects.OnBattlefield(g, id) {
						return nil
					}
					mods := append([]game.Mod{game.AddTypesMod("Creature")}, game.SetBasePTMods(4, 4)...)
					g.RegisterScopedEffectForEffect(ctx.Source(),
						[]game.AffectedObject{game.PinObject(id, land.EnteredBattlefieldAt)}, mods,
						g.PinnedTo(game.IndefiniteDuration(), id),
						"Murasa — becomes a 4/4 creature that's still a land")
					return nil
				}),
				effects.TargetPermanent("target land", effects.Land())),
		},
	})
}
