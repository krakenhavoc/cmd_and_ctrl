package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam9_18_helpers.go — shared pieces of the GAP9 one-offs seam S9-18
// (combat; batch h030, #6479).

// WhenAnOpponentDefeatsThisControlPoint is a Control Point battle's "When
// an opponent defeats this, exile it, then put it onto the battlefield
// under that player's control" (Occupation of Kulrath, Occupation of
// Llanowar). The defeater is the player whose damage or effect removed
// the last defense counter (game.BattleDefeaterOf); the trigger fires
// only when that player is an opponent of the battle's controller. The
// effect runs after the CR 704.5v/w move has put the battle in its
// owner's graveyard: the card is exiled from there, then put onto the
// battlefield under the defeater's control, with `defense` defense
// counters when it is above zero ("with 4 defense counters") and its
// printed defense otherwise (CR 310.4b). A card that has left the
// graveyard by then stays where it is.
func WhenAnOpponentDefeatsThisControlPoint(label string, defense int) game.TriggeredAbility {
	return On(game.EventBattleDefeated, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		if !Self(ev, source, game.Characteristic{}, g) {
			return false
		}
		return controlPointOpponent(g, source.Controller, game.BattleDefeaterOf(ev))
	}, label, func(g *game.Game, item *game.StackItem) error {
		battle := item.SourceCardID
		if item.Trigger == nil {
			return nil
		}
		who := game.BattleDefeaterOf(item.Trigger.Event)
		if !controlPointOpponent(g, item.Controller, who) {
			return nil
		}
		if z := g.FindCardZoneForEffect(battle); z == nil || z.Kind != game.ZoneGraveyard {
			return nil
		}
		if err := g.ExileCardForEffect(battle); err != nil {
			return nil
		}
		if defense > 0 {
			return g.ReturnFromExileWithCountersKeyedForEffect(battle, who, false, map[string]int{game.CounterDefense: defense}, game.KeyedTail{})
		}
		_, err := g.ReturnFromExileToBattlefieldForEffect(battle, who, false)
		return err
	})
}

// controlPointOpponent reports whether `who` is a player still in the
// game other than `controller`: every other player is an opponent.
func controlPointOpponent(g *game.Game, controller, who uuid.UUID) bool {
	if who == uuid.Nil || who == controller {
		return false
	}
	p := g.PlayerByIDForEffect(who)
	return p != nil && !p.Eliminated
}
