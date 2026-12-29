package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Scalesoul Gnome — Artifact Creature — Gnome {3}{R}{W}, 3/5 (Alchemy: The
// Lost Caverns of Ixalan; S82 GAP7 batch f185, #6479):
//
//	"Trample, Haste
//	 Whenever Scalesoul Gnome deals combat damage to a player, discover X,
//	 where X is that damage.
//	 Whenever you play a card from exile, conjure a duplicate of it into
//	 your hand."
//
// X is the damage event's amount (Xyris, the Writhing Storm's reading):
// one event per source and player in a combat damage step. "Play a card
// from exile" is a spell cast from exile or a land played from exile
// (B20PlayedACardFromExile, Prosper's Pact Boon). The trigger notes the
// card as it triggers; the duplicate (S7-13) is that card's printed card
// and perpetual changes, wherever it is as the ability resolves (on the
// stack, on the battlefield, or wherever it went), conjured into your
// hand.
//
// No simplification.
func init() {
	const playLabel = "Scalesoul Gnome — conjure a duplicate of it into your hand"
	play := effects.OnAny([]game.EventKind{game.EventCast, game.EventZoneMove}, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		return effects.B20PlayedACardFromExile(ev, source, g)
	}, playLabel, func(g *game.Game, item *game.StackItem) error {
		ctx := effects.NewContext(g, item)
		_, err := effects.ConjureDuplicates(ctx, ctx.Controller(), game.ZoneHand, game.KeyedTail{}, item.Params.Object.ID)
		return err
	})
	play.Build = func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
		item := game.NewTriggeredItem(source, playLabel)
		item.Params.Object = game.ObjectRef{ID: ev.CardID, Epoch: g.ObjectEpochForEffect(ev.CardID)}
		return item
	}
	// It sees only cards played, a land among them (trig154).
	play = effects.LandPlaysOnly(play)
	effects.Register(effects.Spec{
		OracleID:        "a1b05d3c-db3d-426f-ac00-c614d4e27c78",
		Name:            "Scalesoul Gnome",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"trample", "haste"},
		Discovers:       true,
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisDealsCombatDamageToAPlayer("Scalesoul Gnome — discover X, where X is that damage", func(g *game.Game, item *game.StackItem) error {
				return effects.Discover{N: item.Trigger.Event.Amount}.Apply(effects.NewContext(g, item))
			}),
			play,
		},
	})
}
