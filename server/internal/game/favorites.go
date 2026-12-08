package game

import (
	"slices"
	"strings"

	"github.com/google/uuid"
)

// favorites.go — the favorites list (The Keeper of Favorite Cards, an Unknown
// Event playtest card, S82 seam S10-20, #6479):
//
//	"Whenever The Keeper of Favorite Cards enters or attacks, choose a nonland
//	 card name and add it to your favorites list for this game. (You can have
//	 limitless favorites.)
//	 Your favorite creatures get +1/+0.
//	 Whenever you cast one of your favorite noncreature spells, create a 1/1
//	 white Soldier creature token."
//
// The rules have no favorites list. Its model is the buddy list's
// (buddy_list.go): card names that belong to a player, grow as the player adds
// them and are never erased: Player.Favorites, carried by the snapshot and the
// clone. A name is added once, spelled as the card database spells it (the
// nonland card-name prompt, choose_card_name.go), so "one of your favorites" is
// a name test (CardNameMatches, PermanentHasName). Each addition is logged as
// the player's card-name choice for the card that added it, so the table can
// read the list off the log.

// FavoritesForEffect is a copy of the player's favorites list, in the order
// added. Nil for an empty list or an unknown player.
//
// Caller must hold g.mu.
func (g *Game) FavoritesForEffect(player uuid.UUID) []string {
	p := g.playerByIDLocked(player)
	if p == nil || len(p.Favorites) == 0 {
		return nil
	}
	return append([]string(nil), p.Favorites...)
}

// AddFavoriteForEffect adds the card name `name` to the player's favorites
// list for the card `source`. An empty name, or one already on the list, is
// not added. Reports whether it was.
//
// Caller must hold g.mu (write).
func (g *Game) AddFavoriteForEffect(player, source uuid.UUID, name string) bool {
	name = strings.TrimSpace(name)
	p := g.playerByIDLocked(player)
	if name == "" || p == nil || p.Eliminated {
		return false
	}
	if slices.ContainsFunc(p.Favorites, func(f string) bool { return strings.EqualFold(f, name) }) {
		return false
	}
	// Always replaced, never appended in place: a clone shares the
	// backing array.
	list := make([]string, 0, len(p.Favorites))
	p.Favorites = append(append(list, p.Favorites...), name)
	// "Your favorite creatures get +1/+0" reads the list in the layer pass.
	g.layerVersion.Add(1)
	g.EmitEvent(Event{Kind: EventCardNameChosen, Actor: player, CardID: source, Label: name})
	return true
}

// IsFavoritePermanent reports whether the permanent c has a name on the
// favorites list `favorites` (read through the layers, PermanentHasName).
func IsFavoritePermanent(c Card, favorites []string) bool {
	return slices.ContainsFunc(favorites, func(f string) bool { return PermanentHasName(c, f) })
}

// IsFavoriteSpell reports whether the spell or card c has a name on the
// favorites list `favorites` (CardNameMatches: either half of a split card).
func IsFavoriteSpell(c Card, favorites []string) bool {
	return slices.ContainsFunc(favorites, func(f string) bool { return CardNameMatches(c, f) })
}
