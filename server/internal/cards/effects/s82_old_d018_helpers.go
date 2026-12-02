package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// s82_old_d018_helpers.go — shapes Odyssey gap batch d018 (#5613).

// pardicFirecatOracleID is Pardic Firecat's oracle id.
const pardicFirecatOracleID = "c6498ec5-fbbc-472a-9b40-5481e49efe79"

// GraveyardCountsAsNamed is the one place a card in a graveyard "counts as a
// card named <name>" for a count of cards by name: Pardic Firecat's "If this
// card is in a graveyard, effects from spells named Flame Burst count it as a
// card named Flame Burst". A count of cards named <name> in graveyards asks it
// about each card whose own name is not <name>.
func GraveyardCountsAsNamed(c game.Card, name string) bool {
	return name == "Flame Burst" && c.OracleID == pardicFirecatOracleID
}

// LandCardMilledFromYourLibrary is "a land card is put into your graveyard
// from your library" (Hedge Shredder, Pedantic Learning): a land card its
// controller owns went from their library to their graveyard, whether a mill
// or any other move.
func LandCardMilledFromYourLibrary(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.OldZone != game.ZoneLibrary || ev.NewZone != game.ZoneGraveyard {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && c.IsLand() && c.Owner == source.Controller
}
