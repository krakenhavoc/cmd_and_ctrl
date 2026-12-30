package heuristic

import "testing"

// The issue's windows (#9573) as recorded. Seed 9530030: Exsanguinate for
// X=4, all the mana left, with the other team on 8 on turn 9, and for X=8
// with it on 10 on turn 11. Seed 9520041, turn 6: Gray Merchant for 2 with
// the team on 4.
func TestATeamsLifeDrainWindows(t *testing.T) {
	off := func(c *Config) { c.TeamEachLoss = false }
	// #9291: Gray Merchant (for 4) and Exsanguinate for X=4 each kill the
	// team on 8 with 0 to spare. The tie goes to the one the scorer prices
	// higher, Gray Merchant (it costs one less and leaves a body), not to
	// the last one tried.
	recordedPrompt(t, "9573-exsanguinate-at-eight", off, "Cast Wurmcoil Engine", "Cast Gray Merchant of Asphodel")
	recordedPrompt(t, "9573-exsanguinate-at-ten", off, "Cast Butcher of Malakir", "Cast Exsanguinate for X=8")
	recordedPrompt(t, "9573-gray-merchant-at-four", off, "Cast Arvinox, the Mind Flail", "Cast Gray Merchant of Asphodel")
}
