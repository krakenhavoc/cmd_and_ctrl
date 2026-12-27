package game

import (
	"errors"
	"slices"
	"testing"

	"github.com/google/uuid"
)

// team_life_set_test.go: CR 810.9c, 810.9d (a number for each player) and
// 810.9f, from the pinned CR (2026-09-25), one test per rule.

// setEachLife runs SetEachPlayersLifeForEffect with the numbers in seat
// order and the state checks after it.
func setEachLife(t *testing.T, g *Game, nums ...int) {
	t.Helper()
	g.WithWriteLock(func() {
		var totals []PlayerLifeTotal
		for i, n := range nums {
			totals = append(totals, PlayerLifeTotal{Player: g.Seats[i].ID, Life: n})
		}
		if err := g.SetEachPlayersLifeForEffect(uuid.New(), "Biorhythm", totals); err != nil {
			t.Fatalf("set each life: %v", err)
		}
		g.runStateChecksLocked()
	})
}

// answerTeamLifeMember answers the open CR 810.9d prompt with `pick`,
// checking it was put to `chooser` and offers `want` first.
func answerTeamLifeMember(t *testing.T, g *Game, chooser, want, pick *Player) {
	t.Helper()
	c := pendingOfKind(t, g, PendingChoiceOptionPick)
	if c.Chooser != chooser.ID {
		t.Fatalf("CR 810.9d's prompt went to %v, want the team's primary player %v (CR 805.2)", c.Chooser, chooser.ID)
	}
	if len(c.PickOptions) != 2 || c.PickOptions[0].Player != want.ID {
		t.Fatalf("CR 810.9d's prompt offers %+v, want the two members with %v first", c.PickOptions, want.ID)
	}
	idx := slices.IndexFunc(c.PickOptions, func(o ChoiceOption) bool { return o.Player == pick.ID })
	if err := g.ResolveOptionPick(c.ID, chooser.ID, idx); err != nil {
		t.Fatalf("answer: %v", err)
	}
}

// CR 810.9d: "If an effect would set the life total of each player on a
// team to a number, that team chooses one of its members. On that team,
// only that player is affected." Biorhythm's numbers differ per player:
// each team's primary player (CR 805.2) is asked which member, the member
// whose number is highest offered first, and only that member's number is
// applied to the team. A team whose members' numbers agree is not asked.
// Without teams each player is set to their own number.
func TestEachPlayersLifeBecomesTheirNumberTheTeamChoosesItsMember(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	s := g.Seats
	setEachLife(t, g, 3, 8, 6, 4)
	answerTeamLifeMember(t, g, s[0], s[1], s[0]) // team 1 takes seat 0's 3
	if got := lives(g); !slices.Equal(got, []int{3, 3, 30, 30}) {
		t.Fatalf("after team 1's answer: %v, want [3 3 30 30]", got)
	}
	answerTeamLifeMember(t, g, s[2], s[2], s[3]) // team 2 takes seat 3's 4
	if got := lives(g); !slices.Equal(got, []int{3, 3, 4, 4}) {
		t.Fatalf("after team 2's answer: %v, want [3 3 4 4]", got)
	}
	if len(g.PendingChoices) != 0 {
		t.Fatalf("%d prompts left open", len(g.PendingChoices))
	}

	// One number for a team: nothing to ask.
	setEachLife(t, g, 9, 9, 2, 7)
	answerTeamLifeMember(t, g, s[2], s[3], s[2])
	if got := lives(g); !slices.Equal(got, []int{9, 9, 2, 2}) {
		t.Fatalf("lives %v, want [9 9 2 2]", got)
	}

	ffa := newFourPlayerActiveGame(t)
	setEachLife(t, ffa, 3, 8, 6, 4)
	if got := lives(ffa); !slices.Equal(got, []int{3, 8, 6, 4}) || len(ffa.PendingChoices) != 0 {
		t.Fatalf("without teams: %v with %d prompts, want [3 8 6 4] and none", got, len(ffa.PendingChoices))
	}
}

// CR 810.9c: "If an effect sets a single player's life total to a specific
// number, the player gains or loses the necessary amount of life to end up
// with the new total. The team's life total is adjusted by the amount of
// life that player gained or lost." The rule's example: a team on 25, one
// member's life total becomes 10, and the team ends on 10.
func TestSettingOnePlayersLifeAdjustsTheTeam(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	s := g.Seats
	teamDamage(t, g, s[2], 5) // team 2 on 25
	setLifeOf := func(p *Player, n int) {
		g.WithWriteLock(func() {
			if err := g.setPlayerLifeToLocked(uuid.New(), p, n); err != nil {
				t.Fatal(err)
			}
			g.runStateChecksLocked()
		})
	}
	setLifeOf(s[3], 10)
	if got := lives(g); !slices.Equal(got, []int{30, 30, 10, 10}) {
		t.Fatalf("lives %v, want [30 30 10 10]", got)
	}
	if h := s[3].LifeHistory; len(h) == 0 || h[len(h)-1].Delta != -15 {
		t.Errorf("seat 3's last life change %+v, want a loss of 15", h)
	}
	setLifeOf(s[0], 40)
	if got := lives(g); !slices.Equal(got, []int{40, 40, 10, 10}) {
		t.Fatalf("lives %v, want [40 40 10 10]", got)
	}
}

// CR 810.9f: "If an effect instructs a player to redistribute any number of
// players' life totals, that player may not affect more than one member of
// each team this way." Reverse the Sands' answer that gives both members
// of a team a new total is refused; one member of each team is allowed,
// and moves both teams' totals once. Without teams every player may be
// affected.
func TestRedistributionAffectsOneMemberOfEachTeam(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	s := g.Seats
	teamDamage(t, g, s[0], 20) // team 1 on 10, team 2 on 30
	var id uuid.UUID
	g.WithWriteLock(func() { id = g.AskRedistributeLifeForEffect(s[0].ID, uuid.New(), "") })
	both := []uuid.UUID{s[2].ID, s[3].ID, s[0].ID, s[1].ID}
	if err := g.ResolveRedistributeLife(id, s[0].ID, both); !errors.Is(err, ErrInvalidParam) {
		t.Fatalf("both members of each team redistributed: err %v, want ErrInvalidParam", err)
	}
	if err := g.ResolveRedistributeLife(id, s[0].ID, []uuid.UUID{s[2].ID, s[1].ID, s[0].ID, s[3].ID}); err != nil {
		t.Fatalf("one member of each team: %v", err)
	}
	if got := lives(g); !slices.Equal(got, []int{30, 30, 10, 10}) {
		t.Fatalf("lives %v, want [30 30 10 10]", got)
	}

	ffa := newFourPlayerActiveGame(t)
	p := ffa.Seats
	ffa.ReadSnapshot(func() {
		if !ffa.RedistributeLifeAllowedForEffect([]uuid.UUID{p[0].ID, p[1].ID, p[2].ID, p[3].ID},
			[]uuid.UUID{p[1].ID, p[0].ID, p[3].ID, p[2].ID}) {
			t.Error("without teams, a redistribution among all four players is refused")
		}
	})
}
