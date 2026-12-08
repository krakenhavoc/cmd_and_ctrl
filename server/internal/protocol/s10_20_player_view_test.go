package protocol

import "testing"

// s10_20_player_view_test.go — S82 seam S10-20 (#6479): the seat view's
// game_name (a name an effect changed this turn) and psychic_damage.

func TestPlayerViewCarriesAnEditedNameAndPsychicDamage(t *testing.T) {
	g := newTwoSeatGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	g.WithWriteLock(func() {
		opp.DisplayName = "Robert"
		g.DeleteFirstLetterOfPlayerNameForEffect(opp.ID)
		opp.PsychicDamage = 4
	})
	var mine, theirs PlayerView
	for _, s := range ViewOfGame(g).Seats {
		switch s.ID {
		case me.ID.String():
			mine = s
		case opp.ID.String():
			theirs = s
		}
	}
	if theirs.GameName != "obert" || theirs.DisplayName != "Robert" || theirs.PsychicDamage != 4 {
		t.Errorf("the edited seat: game_name %q, display_name %q, psychic_damage %d; want obert, Robert, 4",
			theirs.GameName, theirs.DisplayName, theirs.PsychicDamage)
	}
	if mine.GameName != "" || mine.PsychicDamage != 0 {
		t.Errorf("an untouched seat carries game_name %q, psychic_damage %d", mine.GameName, mine.PsychicDamage)
	}
}
