package game

import (
	"slices"
	"testing"

	"github.com/google/uuid"
)

// sacrifice_cost_candidates_test.go pins SacrificeCostCandidatesForEffect
// reading the battlefield's world rules once per walk (#6997): the same
// candidates as asking sacrificeCostBarredLocked of each one, under no
// rule, Yasharn's nonland rule and Angel of Jubilation's creature rule.

// anyPermanentSpec is "Sacrifice a permanent".
func anyPermanentSpec() *TargetSpec {
	return &TargetSpec{
		Mode: "permanent", Label: "a permanent",
		Zones: []ZoneKind{ZoneBattlefield},
		Min:   1, Max: 1,
	}
}

// pushWorldRule seats a permanent whose layered view carries the rule.
func pushWorldRule(g *Game, owner *Player, extra ExtraRestriction, third ThirdRestriction) uuid.UUID {
	c := NewCard("World Rule", owner.ID)
	c.TypeLine = "Land"
	c.Controller = owner.ID
	c.effective = &Characteristic{Types: []string{"Land"}, ExtraRestrictions: extra, ThirdRestrictions: third}
	g.Battlefield.PushTop(c)
	return c.InstanceID
}

func pushSacCandidate(g *Game, owner *Player, name, typeLine string) uuid.UUID {
	c := NewCard(name, owner.ID)
	c.TypeLine = typeLine
	c.Controller = owner.ID
	g.Battlefield.PushTop(c)
	return c.InstanceID
}

func TestSacrificeCostCandidatesReadTheWorldRulesOnce(t *testing.T) {
	cases := []struct {
		name  string
		extra ExtraRestriction
		third ThirdRestriction
		want  []string
	}{
		{"no rule", 0, 0, []string{"Bear", "Rock", "Forest", "Rule"}},
		{"Yasharn: no nonland permanent", PlayersCantPayLifeOrSacrificeNonlandToCastOrActivate, 0, []string{"Forest", "Rule"}},
		{"Angel of Jubilation: no creature", 0, PlayersCantPayLifeOrSacrificeCreaturesToCastOrActivate, []string{"Rock", "Forest", "Rule"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := newActiveGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			ids := map[string]uuid.UUID{
				"Bear":   pushSacCandidate(g, me, "Bear", "Creature — Bear"),
				"Rock":   pushSacCandidate(g, me, "Rock", "Artifact"),
				"Forest": pushSacCandidate(g, me, "Forest", "Basic Land — Forest"),
			}
			pushSacCandidate(g, opp, "Their Bear", "Creature — Bear")
			ids["Rule"] = pushWorldRule(g, me, tc.extra, tc.third)

			var got []uuid.UUID
			var oneByOne []uuid.UUID
			g.WithWriteLock(func() {
				got = g.SacrificeCostCandidatesForEffect(me.ID, uuid.Nil, anyPermanentSpec())
				for _, id := range g.costCandidatesLocked(me.ID, uuid.Nil, anyPermanentSpec()).Cards {
					c := findBattlefieldCard(g, id)
					if c != nil && c.Controller == me.ID && !g.sacrificeCostBarredLocked(c) {
						oneByOne = append(oneByOne, id)
					}
				}
			})
			if !slices.Equal(got, oneByOne) {
				t.Errorf("candidates %v, asking each one %v", got, oneByOne)
			}
			for _, name := range []string{"Bear", "Rock", "Forest", "Rule"} {
				if slices.Contains(got, ids[name]) != slices.Contains(tc.want, name) {
					t.Errorf("%s offered = %v, want %v", name, slices.Contains(got, ids[name]), slices.Contains(tc.want, name))
				}
			}
		})
	}
}

// BenchmarkSacrificeCostCandidatesOnATokenBoard is one view's question
// for one ability on a 200-token board.
func BenchmarkSacrificeCostCandidatesOnATokenBoard(b *testing.B) {
	g := newActiveGameWithSeats(b, 4)
	me := g.Seats[0]
	for range 200 {
		pushSacCandidate(g, me, "Spirit", "Token Creature — Spirit")
	}
	spec := anyPermanentSpec()
	b.ResetTimer()
	for b.Loop() {
		g.WithWriteLock(func() { _ = g.SacrificeCostCandidatesForEffect(me.ID, uuid.Nil, spec) })
	}
}
