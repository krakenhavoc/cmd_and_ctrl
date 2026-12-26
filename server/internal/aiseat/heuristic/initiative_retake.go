package heuristic

// initiative_retake.go is Config.PriceInitiativeRetakes (#8338): a bot
// that already holds the initiative and takes it again gets no second
// designation, but "whenever a player takes the initiative, that player
// ventures into Undercity" triggers anyway (CR 726.5).
//
// #8332 and #8338's initiative prices are CrownCards cards while the bot
// doesn't hold the initiative and nothing while it does, so Undermountain
// Adventurer cast by the holder was a bare 3/4 and Dungeoneer's Pack's row
// a Treasure, a card and 3 life with the venture left out. With the switch
// on, such a take is worth one venture at VentureWeight of the room it
// enters, priced as venture_value.go prices a declared venture: the next
// room of the dungeon the bot is in (a venture into Undercity still
// advances the marker in any dungeon it is in, CR 701.49d), or Undercity's
// topmost room when it is in none or in a bottommost room.

// undercityKey is game.UndercityKey (aiseat packages don't import game).
const undercityKey = "undercity"

// initiativeRetakeValue is the venture a take of the initiative causes
// while the bot holds it: zero with the switch off.
func (p *Policy) initiativeRetakeValue(st *state) float64 {
	if !p.cfg.PriceInitiativeRetakes || st.view == nil || st.view.Initiative != st.me {
		return 0
	}
	return p.cfg.VentureWeight * st.nextVentureValueInto(undercityKey)
}
