package game

import (
	"slices"
	"testing"

	"github.com/google/uuid"
)

// team_poison_rules_test.go: CR 701.34b and 810.10b-d, the Two-Headed
// Giant poison rules, from the pinned CR (2026-09-25), one test per rule.
// CR 810.10 and 810.10a are TestTwoHeadedGiantSharedPoison (team_test.go).

func proliferatePlayers(t *testing.T, g *Game, by *Player, players ...*Player) {
	t.Helper()
	var ids []uuid.UUID
	for _, p := range players {
		ids = append(ids, p.ID)
	}
	g.WithWriteLock(func() {
		if err := g.ProliferateForEffect(by.ID, uuid.Nil, nil, ids); err != nil {
			t.Fatalf("proliferate: %v", err)
		}
	})
}

// CR 701.34b: "In a Two-Headed Giant game, poison counters are shared by
// the team. If more than one player on a team is chosen this way, only one
// of those players can be given an additional poison counter. The player
// who proliferates chooses which player that is." Proliferating both
// members of a poisoned team gives the team one poison counter, to the
// member chosen first; each member's own experience counter still grows.
// Without teams each chosen player gets their own.
func TestProliferateGivesOnePoisonCounterToATeam(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	s := g.Seats
	giveCounter(t, g, s[2], CounterPoison, 2)
	giveCounter(t, g, s[3], CounterExperience, 1)
	giveCounter(t, g, s[2], CounterExperience, 1)
	proliferatePlayers(t, g, s[0], s[3], s[2])
	if a, b := playerCounter(g, s[2], CounterPoison), playerCounter(g, s[3], CounterPoison); a != 3 || b != 3 {
		t.Fatalf("team poison %d/%d after proliferating both members, want 3 on both", a, b)
	}
	if a, b := playerCounter(g, s[2], CounterExperience), playerCounter(g, s[3], CounterExperience); a != 2 || b != 2 {
		t.Errorf("experience %d/%d, want 2 each (only poison is shared)", a, b)
	}
	var to []uuid.UUID
	for _, ev := range playerCounterEvents(g) {
		if ev.Label == CounterPoison && ev.Amount > 0 && ev.Actor == s[0].ID {
			to = append(to, ev.Target)
		}
	}
	if len(to) == 0 || to[len(to)-1] != s[3].ID {
		t.Errorf("the poison counter went to %v, want the member chosen first (%v)", to, s[3].ID)
	}

	ffa := newFourPlayerActiveGame(t)
	p := ffa.Seats
	giveCounter(t, ffa, p[2], CounterPoison, 2)
	giveCounter(t, ffa, p[3], CounterPoison, 2)
	proliferatePlayers(t, ffa, p[0], p[2], p[3])
	if a, b := playerCounter(ffa, p[2], CounterPoison), playerCounter(ffa, p[3], CounterPoison); a != 3 || b != 3 {
		t.Errorf("without teams poison %d/%d, want 3 each", a, b)
	}
}

// CR 810.10b: "If an effect says that a player loses poison counters, that
// player's team loses that many poison counters."
func TestLosingPoisonCountersReducesTheTeam(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	s := g.Seats
	giveCounter(t, g, s[0], CounterPoison, 5)
	giveCounter(t, g, s[2], CounterPoison, 4)
	giveCounter(t, g, s[1], CounterPoison, -2)
	if a, b := playerCounter(g, s[0], CounterPoison), playerCounter(g, s[1], CounterPoison); a != 3 || b != 3 {
		t.Fatalf("team 1 poison %d/%d after a member lost 2, want 3 on both", a, b)
	}
	if g.Teams[0].Poison != 3 || g.Teams[1].Poison != 4 {
		t.Errorf("team poison %d and %d, want 3 and 4", g.Teams[0].Poison, g.Teams[1].Poison)
	}
	giveCounter(t, g, s[0], CounterPoison, -9)
	if a, b := playerCounter(g, s[0], CounterPoison), playerCounter(g, s[1], CounterPoison); a != 0 || b != 0 {
		t.Errorf("team 1 poison %d/%d after losing more than it had, want 0", a, b)
	}
}

// CR 810.10c: "If an effect says that a player can't get poison counters,
// no player on that player's team can get poison counters." Melira's
// "can't get additional poison counters" on one member, and Suncleanser's
// "can't get counters" on one member, stop the teammate's poison; the
// teammate's other counters and the other team's poison are untouched.
func TestCantGetPoisonCountersCoversTheTeam(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	s := g.Seats
	g.WithWriteLock(func() {
		if !g.PlayerCantGetPoisonThisTurnForEffect(uuid.Nil, s[0].ID, "Melira") {
			t.Fatal("not registered")
		}
	})
	giveCounter(t, g, s[1], CounterPoison, 2)
	giveCounter(t, g, s[1], CounterExperience, 1)
	giveCounter(t, g, s[2], CounterPoison, 2)
	if a, b := playerCounter(g, s[0], CounterPoison), playerCounter(g, s[1], CounterPoison); a != 0 || b != 0 {
		t.Fatalf("team 1 got poison %d/%d through Melira, want 0", a, b)
	}
	if n := playerCounter(g, s[1], CounterExperience); n != 1 {
		t.Errorf("the teammate's experience is %d, want 1", n)
	}
	if n := playerCounter(g, s[3], CounterPoison); n != 2 {
		t.Errorf("the other team's poison is %d, want 2", n)
	}

	src := pushTypedTestCard(g, Card{Name: "Suncleanser", TypeLine: "Creature — Human Cleric", Owner: s[0].ID, Controller: s[0].ID, Power: 1, Toughness: 4})
	g.WithWriteLock(func() {
		d, ok := g.ForAsLongAsOnBattlefieldDuration(src)
		if !ok || !g.PlayerCantGetCountersForDurationForEffect(src, s[3].ID, d, "Suncleanser") {
			t.Fatal("not registered")
		}
	})
	giveCounter(t, g, s[2], CounterPoison, 1)
	giveCounter(t, g, s[2], CounterExperience, 1)
	if a, b := playerCounter(g, s[2], CounterPoison), playerCounter(g, s[3], CounterPoison); a != 2 || b != 2 {
		t.Errorf("team 2 poison %d/%d, want it to stay at 2", a, b)
	}
	if n := playerCounter(g, s[2], CounterExperience); n != 1 {
		t.Errorf("the teammate's experience is %d, want 1", n)
	}
}

// CR 810.10d: "If a rule or effect needs to know what kinds of counters an
// individual player has, that effect uses the kinds of counters that
// player has and the kinds of counters that player's team has. A player
// is "poisoned" if that player's team has one or more poison counters."
// The team's poison is a kind each member has (a proliferate offers and
// grows it), a member's experience is theirs alone, and a teammate of the
// poisoned member is poisoned.
func TestTeamCounterKindsAndPoisoned(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	s := g.Seats
	giveCounter(t, g, s[2], CounterPoison, 1)
	giveCounter(t, g, s[3], CounterExperience, 1)
	g.ReadSnapshot(func() {
		if got := sortedCounterKinds(s[3].Counters); !slices.Equal(got, []string{CounterExperience, CounterPoison}) {
			t.Errorf("seat 3's kinds %v, want its experience and the team's poison", got)
		}
		if got := sortedCounterKinds(s[2].Counters); !slices.Equal(got, []string{CounterPoison}) {
			t.Errorf("seat 2's kinds %v, want the team's poison only", got)
		}
		_, players := g.ProliferateCandidatesForEffect()
		if !slices.Contains(players, s[3].ID) || !slices.Contains(players, s[2].ID) {
			t.Errorf("proliferate offers %v, want both members of the poisoned team", players)
		}
		r := AttackTargetRestriction{DefenderMustBePoisoned: true}
		if why := r.unmetDefenderClauseLocked(g, s[0].ID, s[3].ID, uuid.Nil); why != "" {
			t.Errorf("seat 3 reads as not poisoned (%q), though its team has a poison counter", why)
		}
		if why := r.unmetDefenderClauseLocked(g, s[2].ID, s[0].ID, uuid.Nil); why == "" {
			t.Error("seat 0 reads as poisoned, though its team has none")
		}
	})
}
