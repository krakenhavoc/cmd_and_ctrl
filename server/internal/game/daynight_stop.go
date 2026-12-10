package game

// daynight_stop.go is "it stops being day or night" (The Weekly Princess,
// GAP7 batch f245, #6479). CR 731.1 says that once it has become day or
// night the game has exactly one of the two from then on; a card's
// instruction overrides that (CR 101.1), and the game is back to the state
// it started in: neither designation. CR 731.2c then applies (the untap-step
// check doesn't happen and it remains neither) until an effect or a
// daybound / nightbound permanent makes it day or night again.

// StopBeingDayOrNightForEffect is "it stops being day or night". Already
// neither, it does nothing. No event: day did not become night.
//
// Caller must hold g.mu in write mode.
func (g *Game) StopBeingDayOrNightForEffect() {
	if g.DayNight.Designation == DesignationNeither {
		return
	}
	g.DayNight.Designation = DesignationNeither
}
