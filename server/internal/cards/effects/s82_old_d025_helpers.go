package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// OldD025SharedCreatureTypeCount counts the OTHER creatures on the battlefield
// that share a creature type with host (Alpha Status). It walks
// g.Battlefield.Cards directly because it runs inside a layer pass.
func OldD025SharedCreatureTypeCount(g *game.Game, viewer uuid.UUID, host *game.Card) int {
	if g == nil || g.Battlefield == nil || host == nil {
		return 0
	}
	n := 0
	for i := range g.Battlefield.Cards {
		other := &g.Battlefield.Cards[i]
		if !g.SeesForEffect(viewer, other) {
			continue
		}
		if other.InstanceID == host.InstanceID || !other.IsCreature() {
			continue
		}
		if game.SharesCreatureType(host, other) {
			n++
		}
	}
	return n
}

// OldD025TotalManaValueOtherCreaturesYouControl is Ancient Ooze's count.
func OldD025TotalManaValueOtherCreaturesYouControl(g *game.Game, source *game.Card) int {
	if g == nil || g.Battlefield == nil || source == nil {
		return 0
	}
	n := 0
	for i := range g.Battlefield.Cards {
		other := &g.Battlefield.Cards[i]
		if other.InstanceID == source.InstanceID || !other.IsCreature() || other.Controller != source.Controller {
			continue
		}
		n += other.ManaValue()
	}
	return n
}

// OldD025APermanentWasTurnedFaceUp is "whenever a permanent is turned face
// up": any permanent, whoever controls it.
func OldD025APermanentWasTurnedFaceUp(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Kind != game.EventTurnedFaceUp {
		return false
	}
	_, ok := g.LookupCardForEffect(ev.CardID)
	return ok
}

// OldD025ADragonEnters is "when a Dragon enters": a Dragon creature that has
// entered the battlefield under any player's control.
func OldD025ADragonEnters(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Kind != game.EventETB {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && c.IsCreature() && c.HasSubtype(source.TextSubtype("Dragon")) && OnBattlefield(g, ev.CardID)
}

// OldD025ReturnThisFromGraveyardToBattlefield returns the trigger's source
// from its owner's graveyard to the battlefield, if it is still there.
func OldD025ReturnThisFromGraveyardToBattlefield(g *game.Game, item *game.StackItem) error {
	if z := g.FindCardZoneForEffect(item.SourceCardID); z == nil || z.Kind != game.ZoneGraveyard {
		return nil
	}
	return ReturnFromGraveyardTogether{Targets: []uuid.UUID{item.SourceCardID}}.Apply(NewContext(g, item))
}
