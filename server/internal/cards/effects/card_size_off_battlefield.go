package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// ReadsCardSizeOffBattlefield marks a static that reads the power or
// toughness of cards in a graveyard or in exile (Carrion Grub, Sutured
// Ghoul). A `*` there is worked out by that card's own
// characteristic-defining ability (CR 208.2a), so the static depends on
// whatever that ability counts: Serra Avatar's life total, Psychosis
// Crawler's hand, a card in exile, a library, the clock. Graveyards, the
// board, counters and the turn drop the cached layers for every static.
//
// The hints are the ones the catalog's layer-7a abilities declare; one that
// needs a new hint adds it here too.
func ReadsCardSizeOffBattlefield(s game.StaticAbility) game.StaticAbility {
	s.DependsOnLifeTotal = true
	s.DependsOnHandSize = true
	s.DependsOnExile = true
	s.DependsOnLibrarySize = true
	s.DependsOnCalendarHour = true
	s.DependsOnEvents = append(s.DependsOnEvents[:len(s.DependsOnEvents):len(s.DependsOnEvents)], game.EventZoneMove, game.EventDrawCard)
	return s
}
