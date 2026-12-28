package game

import "testing"

// MaxOpponents is the most any table allows: every legal Emperor shape, a
// Star seat's four and a free-for-all's three (#9687).
func TestMaxOpponentsCoversEveryTable(t *testing.T) {
	most := max(MaxPlayers, StarSeats) - 1
	for size := EmperorMinTeamSize; size <= EmperorMaxTeamSize; size++ {
		for teams := 2; teams <= EmperorMaxTeams; teams++ {
			if size*teams <= EmperorMaxSeats {
				most = max(most, size*(teams-1))
			}
		}
	}
	if MaxOpponents != most {
		t.Errorf("MaxOpponents = %d, but a table can give a player %d", MaxOpponents, most)
	}
}
