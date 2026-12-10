package cardsmi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mojave Desert — Plane — Las Vegas (ounk):
//
//	"Whenever you planeswalk here, each player searches their library for
//	 up to two basic land or Desert cards and puts them onto the
//	 battlefield tapped, then shuffles their library. If a Desert entered
//	 the battlefield under a player's control this way, they create a 1/1
//	 black Snake creature token with deathtouch.
//	 Whenever Chaos ensues, create X 1/1 black Snake creature token with
//	 deathtouch, where X is 1 plus the number of nonbasic land types among
//	 lands that player controls."
//
// A plane (ADR 0216 slice 4); "you" is the planar controller. Each player's
// search is its own, in seat order, and hands the cards that entered to a
// keyed tail that makes that player's Snake if one of them is a Desert.
//
// Built under the owner's Q23 reading (docs/rulings/un-readings.md,
// #6479): "that player" in the chaos ability is the player for whom chaos
// ensues: the player who rolled the chaos face, or the controller of the
// spell or ability that said chaos ensues (the event's Actor). The planar
// controller creates the Snakes; X counts the land types other than CR
// 305.6's five basic ones (CR 205.3i's list) among the lands that player
// controls now.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "8c30e40a-6224-49a3-842c-662036d88e87",
		Name:            "Mojave Desert",
		Completeness:    effects.CompletenessFull,
		CaveatIsReading: true,
		Caveats:         []string{"When chaos ensues, X counts the lands of the player who rolled chaos or whose spell or ability made chaos ensue."},
		Triggered: []game.TriggeredAbility{
			effects.WhenYouPlaneswalkToThis("Mojave Desert — each player searches for up to two basic land or Desert cards and puts them onto the battlefield tapped; a player who got a Desert creates a 1/1 black Snake with deathtouch",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					for _, p := range g.Seats {
						if p == nil || p.Eliminated {
							continue
						}
						if err := (effects.SearchLibrary{
							Player:        p.ID,
							Predicate:     mojaveDesertFindable,
							Dest:          game.ZoneBattlefield,
							Limit:         2,
							UpTo:          true,
							TappedOnEntry: true,
							Shuffle:       true,
							Reason:        "Mojave Desert — search for up to two basic land or Desert cards",
							ThenTail:      game.KeyedTail{Ref: mojaveDesertSnake, Player: p.ID, Source: item.SourceCardID},
						}).Apply(ctx); err != nil {
							return err
						}
					}
					return nil
				}),
			effects.WheneverChaosEnsues("Mojave Desert — create X 1/1 black Snakes with deathtouch, where X is 1 plus the number of nonbasic land types among lands that player controls",
				func(g *game.Game, item *game.StackItem) error {
					that := item.Controller
					if item.Trigger != nil && item.Trigger.Event.Actor != uuid.Nil {
						that = item.Trigger.Event.Actor
					}
					x := 1 + NonbasicLandTypeCount(g, that)
					return effects.CreateToken{Template: effects.TokenCard("1/1 black Snake with deathtouch"), N: x}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

func mojaveDesertFindable(c game.Card) bool {
	return effects.IsBasicLand(c) || (c.IsLand() && c.HasSubtype("Desert"))
}

// mojaveDesertSnake is "If a Desert entered the battlefield under a
// player's control this way, they create a 1/1 black Snake": the tail's
// Player is the searching player, and the IDs are what entered.
var mojaveDesertSnake = effects.CardTail("tail/mojave-desert-snake", func(ctx *effects.Context, o game.TailOutcome) error {
	player := o.Tail.Player
	for _, id := range o.IDs {
		c, ok := ctx.Game.LookupCardForEffect(id)
		if ok && c.Controller == player && c.IsLand() && c.HasSubtype("Desert") && effects.OnBattlefield(ctx.Game, id) {
			return effects.CreateToken{Controller: player, Template: effects.TokenCard("1/1 black Snake with deathtouch"), N: 1}.Apply(ctx)
		}
	}
	return nil
})

// NonbasicLandTypeCount is the number of land types other than the five
// basic ones (CR 205.3i, CR 305.6) among the lands `controller` controls,
// now.
func NonbasicLandTypeCount(g *game.Game, controller uuid.UUID) int {
	if g == nil {
		return 0
	}
	lands := g.BattlefieldCardsForEffect()
	n := 0
	for _, t := range game.LandTypes {
		if game.IsBasicLandType(t) {
			continue
		}
		for _, c := range lands {
			if c.Controller == controller && c.IsLand() && c.HasSubtype(t) {
				n++
				break
			}
		}
	}
	return n
}
