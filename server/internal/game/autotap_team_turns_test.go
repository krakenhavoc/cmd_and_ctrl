package game

import "testing"

// autotap_team_turns_test.go — tap67 (#8599). Under shared team turns the
// active seat is the team's primary player and the teammate is active too
// (CR 805.4a), with a land drop of their own (CR 805.4c). The auto-tapper's
// held-card reads asked for the primary seat alone, so a teammate's land in
// hand was no source for later this turn, and board order decided which
// land paid a generic pip. Ordering only (#1212).

// An Island and a Mountain, a Mountain in hand with the land drop unused,
// and a {U}{R} sorcery held: a {1} is paid with the Mountain, so the
// Island and the Mountain played next pay the sorcery. Both seats of the
// active team, both board orders.
func TestAutoTapCountsATeammatesLandDropForAHeldCard(t *testing.T) {
	for _, seat := range []int{0, 1} {
		for _, order := range [][]string{{"Mountain", "Island"}, {"Island", "Mountain"}} {
			g := newTwoHeadedGiantGame(t)
			advanceToStepOfSeat(t, g, 0, StepPrecombatMain)
			p := g.Seats[seat]
			held := NewCard("Held Sorcery", p.ID)
			held.TypeLine, held.ManaCost = "Sorcery", "{U}{R}"
			land := NewCard("Mountain", p.ID)
			land.TypeLine = "Basic Land — Mountain"
			cast := NewCard("Probe Instant", p.ID)
			cast.TypeLine, cast.ManaCost = "Instant", "{1}"
			p.Hand.Cards = []Card{held, land, cast}
			ids := map[string]Card{}
			for _, n := range order {
				ids[n] = Card{InstanceID: pushBattlefieldForTest(g, p.ID, n, "Basic Land — "+n, "")}
			}
			if err := g.CastSpell(p.ID, cast.InstanceID, CastSpellParams{Strict: true, AutoTap: true}); err != nil {
				t.Fatalf("seat %d %v: %v", seat, order, err)
			}
			tapped := map[string]bool{}
			for n, c := range ids {
				tapped[n] = tappedForTest(g, c.InstanceID)
			}
			if !tapped["Mountain"] || tapped["Island"] {
				t.Errorf("seat %d, board %v: tapped %v, want the Mountain: the Island and the Mountain in hand pay the held {U}{R}", seat, order, tapped)
			}
		}
	}
}

// Only the active team's players have a land drop to count: the other
// team's land in hand is no source this turn.
func TestAutoTapLandDropIsTheActiveTeamsOnly(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	advanceToStepOfSeat(t, g, 0, StepPrecombatMain)
	g.WithWriteLock(func() {
		for seat, want := range []int{1, 1, 0, 0} {
			p := g.Seats[seat]
			land := NewCard("Mountain", p.ID)
			land.TypeLine = "Basic Land — Mountain"
			p.Hand.Cards = []Card{land}
			if got := landDropColors(g, p.ID); len(got) != want {
				t.Errorf("seat %d: land drop colours %v, want %d", seat, got, want)
			}
		}
	})
}
