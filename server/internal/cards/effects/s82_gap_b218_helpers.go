package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap_b218_helpers.go — helpers for GAP batch 218 (#5948), Commander
// Legends: Battle for Baldur's Gate legends and red creatures.

// GapB218CastFromExileOrLandEntersFromExile is Faldorn's condition: "you cast a
// spell from exile or a land you control enters from exile". A cast reads the
// origin the announce record stamped in OldZone (CR 601.2a); a land reads a zone
// move from exile onto the battlefield (CR 400.7), however it got there, with
// the land under the source's controller's control as it entered.
func GapB218CastFromExileOrLandEntersFromExile(ev game.Event, source *game.Card, g *game.Game) bool {
	switch ev.Kind {
	case game.EventCast:
		return ev.Actor == source.Controller && ev.OldZone == game.ZoneExile
	case game.EventZoneMove:
		if ev.OldZone != game.ZoneExile || ev.NewZone != game.ZoneBattlefield {
			return false
		}
		c, ok := g.LookupCardForEffect(ev.CardID)
		return ok && c.IsLand() && c.Controller == source.Controller
	}
	return false
}

// GapB218IsEnchanted reports whether an Aura is attached to the permanent
// (an Equipment does not enchant), read through effective subtypes.
func GapB218IsEnchanted(g *game.Game, c game.Card) bool { return b15IsEnchanted(g, c) }

// GapB218HasAManaAbility is "a creature with a mana ability" (CR 605.1): an
// activated or triggered mana ability it has right now, printed or granted by an
// effect (ManaAbilitiesForCard reads the layered view).
func GapB218HasAManaAbility(c game.Card) bool {
	return len(game.ManaAbilitiesForCard(c)) > 0 || len(game.ManaTriggersForCard(c)) > 0
}
