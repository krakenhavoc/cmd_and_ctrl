package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// OldD027DragonAuraReturn is the last line of Dragon Fangs, Scales, Shadow and
// Wings: "When a creature with mana value 6 or greater enters, you may return
// this card from your graveyard to the battlefield attached to that creature."
// Dragon Breath's trigger: it works from the graveyard only (CR 113.6) and
// fires for any such creature under any player's control; the Aura returns
// only if it can legally enchant that creature (CR 303.4).
func OldD027DragonAuraReturn(card string) game.TriggeredAbility {
	t := Optional(On(game.EventETB, func(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
		c, ok := g.LookupCardForEffect(ev.CardID)
		return ok && c.IsCreature() && c.ManaValue() >= 6 && OnBattlefield(g, ev.CardID)
	}, card+" — you may return this card from your graveyard to the battlefield attached to that creature",
		SmokeShroudReturn), card+" — return it attached to that creature?")
	t.Zones = []game.ZoneKind{game.ZoneGraveyard}
	return t
}

// CardsStillInExile is the cards of pool that are still in exile: one that has
// left since is a new object (CR 400.7) and can no longer be chosen or
// returned (Thieves' Auction, Dimensional Breach).
func CardsStillInExile(g *game.Game, pool []uuid.UUID) []uuid.UUID {
	var out []uuid.UUID
	for _, id := range pool {
		if z := g.FindCardZoneForEffect(id); z != nil && z.Kind == game.ZoneExile {
			out = append(out, id)
		}
	}
	return out
}
