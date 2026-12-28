package heuristic

import "testing"

// The issue's windows (#9573) as recorded. Seed 9530030: Exsanguinate for
// X=4, all the mana left, with the other team on 8 on turn 9, and for X=8
// with it on 10 on turn 11. Seed 9520041, turn 6: Gray Merchant for 2 with
// the team on 4.
func TestATeamsLifeDrainWindows(t *testing.T) {
	off := func(c *Config) { c.TeamEachLoss = false }
	recordedPrompt(t, "9573-exsanguinate-at-eight", off, "Cast Wurmcoil Engine", "Cast Exsanguinate for X=4")
	recordedPrompt(t, "9573-exsanguinate-at-ten", off, "Cast Butcher of Malakir", "Cast Exsanguinate for X=8")
	recordedPrompt(t, "9573-gray-merchant-at-four", off, "Cast Arvinox, the Mind Flail", "Cast Gray Merchant of Asphodel")
}
