package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sandcloud Harbinger — Creature — Elemental Horse {2}{W}, 2/4 (Year of the
// Bloomburrow, Arena Alchemy; #6479):
//
//	"When Sandcloud Harbinger enters, conjure three cards named Sunscorched
//	 Desert into the top ten cards of each player's library at random.
//	 Whenever a player plays a Desert, that player draws a card and you gain 3
//	 life."
//
// Each player conjures the three cards, owns them and puts them into their own
// library (CR 400.3), each at a position drawn at random so that all three are
// among the top ten cards (a library shorter than ten takes them among all it
// has). The second trigger reads a land PLAYED (not put onto the battlefield)
// whose subtype is Desert, as it entered; the player who played it draws, and
// the Harbinger's controller gains the life.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "eb2a99ea-057f-45db-a711-e1de64f501b8",
		Name:         "Sandcloud Harbinger",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Sandcloud Harbinger — conjure three cards named Sunscorched Desert into the top ten cards of each player's library at random",
				effects.Do(effects.CheckConjure("Sandcloud Harbinger", effects.Conjure{
					Names:      []string{"Sunscorched Desert", "Sunscorched Desert", "Sunscorched Desert"},
					Zone:       game.ZoneLibrary,
					RandomTopN: 10,
					EachPlayer: true,
				}))),
			effects.On(game.EventZoneMove, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				if !effects.B20LandPlayed(ev, g) {
					return false
				}
				c, ok := g.LookupCardForEffect(ev.CardID)
				return ok && c.HasSubtype(source.TextSubtype("Desert"))
			}, "Sandcloud Harbinger — that player draws a card and you gain 3 life", sandcloudHarbingerDesertPlayed),
		},
	})
}

// sandcloudHarbingerDesertPlayed is "that player draws a card and you gain 3
// life": the draw is the player who played the Desert's, the life the
// Harbinger's controller's.
func sandcloudHarbingerDesertPlayed(g *game.Game, item *game.StackItem) error {
	if item.Trigger == nil {
		return nil
	}
	ctx := effects.NewContext(g, item)
	if err := (effects.DrawCards{Player: item.Trigger.Event.Actor, N: 1}).Apply(ctx); err != nil {
		return err
	}
	return effects.GainLife{Amount: 3}.Apply(ctx)
}
