package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Archaeomancer's Map — Artifact {2}{W} (EDHREC top 1,000, #3654):
//
//	"When this artifact enters, search your library for up to two basic
//	 Plains cards, reveal them, put them into your hand, then shuffle.
//	 Whenever a land an opponent controls enters, if that player
//	 controls more lands than you, you may put a land card from your
//	 hand onto the battlefield."
//
// The search is a Plains-only fetch (up to two, to hand, revealed). The
// catch-up half is an intervening-if (CR 603.4): the land that entered
// belongs to an opponent who now controls strictly more lands than you.
// It is checked again as the ability resolves, about that same opponent
// (recorded on the item, as the land may have left), so two triggers from
// one land stop once the first has caught you up.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ef833546-f755-4ac5-867a-3926984e68a0",
		Name:         "Archaeomancer's Map",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Archaeomancer's Map — search for up to two basic Plains", func(g *game.Game, item *game.StackItem) error {
				return effects.SearchLibrary{
					Player:    item.Controller,
					Predicate: effects.IsBasicLandWithSubtype("plains"),
					Dest:      game.ZoneHand,
					Limit:     2,
					Reveal:    true,
					Shuffle:   true,
					Reason:    "Archaeomancer's Map — up to two basic Plains cards",
				}.Apply(effects.NewContext(g, item))
			}),
			effects.InterveningIf(effects.CondBoard{
				Name: "that player controls more lands than you",
				Test: func(ctx *effects.Context) bool {
					return effects.B11OpponentControlsMoreThanYou(ctx.Game, ctx.Controller(), ctx.Item.Params.Player, game.Card.IsLand)
				},
			}, game.TriggeredAbility{
				Watches: []game.EventKind{game.EventETB},
				AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
					if source == nil {
						return false
					}
					land, ok := g.LookupCardForEffect(ev.CardID)
					return ok && land.IsLand() && g.IsOpponent(source.Controller, land.Controller) &&
						effects.B11OpponentControlsMoreThanYou(g, source.Controller, land.Controller, game.Card.IsLand)
				},
				Key: archaeomancersMapLandLabel,
				Build: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
					item := game.NewTriggeredItem(source, archaeomancersMapLandLabel)
					if land, ok := g.LookupCardForEffect(ev.CardID); ok {
						item.Params.Player = land.Controller
					}
					return item
				},
				Effect: effects.Do(effects.MayPutALandFromHand("Archaeomancer's Map")),
			}),
		},
	})
}

// archaeomancersMapLandLabel is the catch-up trigger's stack label.
const archaeomancersMapLandLabel = "Archaeomancer's Map — you may put a land card from your hand onto the battlefield"
