package testso

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// opponent_controls_team_8732_test.go — #8732: "an opponent controls" does
// not reach a teammate's permanents (CR 102.3), and "you don't control" and
// "for each player" still do. At a free-for-all table the two wordings are
// the same set.

// table8732 is a started table with one Bear for each seat, by seat owner.
func table8732(t *testing.T, seats int, patch game.SettingsPatch) (*game.Game, map[uuid.UUID]uuid.UUID) {
	t.Helper()
	g := game.NewGame()
	if err := g.UpdateSettings(uuid.Nil, patch); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	for i := 0; i < seats; i++ {
		deck := make([]game.Card, 20)
		for j := range deck {
			deck[j] = game.NewCard("basic-filler", uuid.Nil)
		}
		if _, err := g.AddPlayer(string(rune('A'+i)), deck); err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
	}
	if err := g.Start(rand.New(rand.NewPCG(11, 22))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	for i := range g.Seats { // hands are kept in turn order
		if err := g.KeepHand(g.Seats[(g.Turn.ActiveSeat+i)%seats].ID); err != nil {
			t.Fatalf("KeepHand: %v", err)
		}
	}
	effectstest.AdvanceToMain(t, g)
	bears := map[uuid.UUID]uuid.UUID{}
	for _, p := range g.Seats {
		bears[p.ID] = bear8732(g, p.ID, 2)
	}
	return g, bears
}

func bear8732(g *game.Game, owner uuid.UUID, size int) uuid.UUID {
	id := uuid.New()
	g.WithWriteLock(func() {
		g.Battlefield.PushTop(game.Card{InstanceID: id, Name: "Bear", TypeLine: "Creature — Bear",
			Owner: owner, Controller: owner, Power: size, Toughness: size})
	})
	return id
}

func tables8732(t *testing.T, run func(t *testing.T, g *game.Game, bears map[uuid.UUID]uuid.UUID)) {
	on := true
	for _, c := range []struct {
		name  string
		seats int
		patch game.SettingsPatch
	}{
		{"free-for-all", 4, game.SettingsPatch{}},
		{"Two-Headed Giant", 4, game.SettingsPatch{TwoHeadedGiant: &on}},
		{"Emperor", game.EmperorSeats, game.SettingsPatch{Emperor: &on}},
	} {
		t.Run(c.name, func(t *testing.T) {
			g, bears := table8732(t, c.seats, c.patch)
			run(t, g, bears)
		})
	}
}

// bearsOf are the Bears of the seats `keep` accepts, sorted.
func bearsOf(g *game.Game, bears map[uuid.UUID]uuid.UUID, keep func(p *game.Player) bool) []uuid.UUID {
	var out []uuid.UUID
	for _, p := range g.Seats {
		if keep(p) {
			out = append(out, bears[p.ID])
		}
	}
	return sorted8732(out)
}

func sorted8732(ids []uuid.UUID) []uuid.UUID {
	ids = slices.Clone(ids)
	slices.SortFunc(ids, func(a, b uuid.UUID) int { return slices.Compare(a[:], b[:]) })
	return ids
}

func TestOpponentControlsIsNotATeammate(t *testing.T) {
	tables8732(t, func(t *testing.T, g *game.Game, bears map[uuid.UUID]uuid.UUID) {
		me := g.Seats[g.Turn.ActiveSeat]
		opponents := bearsOf(g, bears, func(p *game.Player) bool { return g.IsOpponent(me.ID, p.ID) })
		others := bearsOf(g, bears, func(p *game.Player) bool { return p.ID != me.ID })
		if g.TeamsInPlay() == (len(opponents) == len(others)) {
			t.Fatalf("%d opponents of %d other players", len(opponents), len(others))
		}
		for _, c := range []struct {
			name string
			spec *game.TargetSpec
			want []uuid.UUID
		}{
			{"an opponent controls", effects.TargetCreature("x", effects.OpponentControls()), opponents},
			{"you don't control", effects.TargetCreature("x", effects.YouDontControl()), others},
			{"creature an opponent controls (All Will Be One)", effects.B12TargetOpponentOrTheirCreatureOrPlaneswalker(), opponents},
		} {
			if got := sorted8732(g.SpecCandidatesForEffect(me.ID, c.spec).Cards); !slices.Equal(got, c.want) {
				t.Errorf("%s: %d candidates, want %d", c.name, len(got), len(c.want))
			}
		}
	})
}

// "For each opponent" binds a clause to each opponent and none to a
// teammate, so a required one never demands a teammate's permanent. "For
// each player" keeps a clause for the teammate.
func TestPerOpponentClausesSkipATeammate(t *testing.T) {
	tables8732(t, func(t *testing.T, g *game.Game, bears map[uuid.UUID]uuid.UUID) {
		me := g.Seats[g.Turn.ActiveSeat]
		opponents := bearsOf(g, bears, func(p *game.Player) bool { return g.IsOpponent(me.ID, p.ID) })
		others := bearsOf(g, bears, func(p *game.Player) bool { return p.ID != me.ID })
		reach := func(clause func(n int) *game.TargetSpec) (cards []uuid.UUID) {
			for n := 1; n < len(g.Seats); n++ {
				got := g.SpecCandidatesForEffect(me.ID, clause(n)).Cards
				if len(got) > 1 {
					t.Errorf("clause %d reaches %d permanents, want one player's", n, len(got))
				}
				cards = append(cards, got...)
			}
			return sorted8732(cards)
		}
		for _, c := range []struct {
			name   string
			clause func(n int) *game.TargetSpec
			want   []uuid.UUID
		}{
			{"up to one, each opponent", func(n int) *game.TargetSpec {
				return effects.TargetCreature("x", effects.ControlledByNthOpponent(n))
			}, opponents},
			{"up to one, each player", func(n int) *game.TargetSpec {
				return effects.TargetCreature("x", effects.ControlledByNthPlayer(n))
			}, others},
			{"required, each opponent", func(n int) *game.TargetSpec {
				return effects.ForNthOpponent(n, effects.TargetCreature("x"))
			}, opponents},
			{"required, each player", func(n int) *game.TargetSpec {
				return effects.ForNthPlayer(n, effects.TargetCreature("x"))
			}, others},
		} {
			if got := reach(c.clause); !slices.Equal(got, c.want) {
				t.Errorf("%s: the clauses reach %d creatures, want %d", c.name, len(got), len(c.want))
			}
		}
		// The first opponents come first: the numbering has no gap where a
		// teammate sits.
		for n := 1; n <= len(opponents); n++ {
			if g.OpponentSeatAfter(me.ID, n) == nil {
				t.Errorf("no opponent %d of %d", n, len(opponents))
			}
		}
		if p := g.OpponentSeatAfter(me.ID, len(opponents)+1); p != nil {
			t.Errorf("an opponent past the last: %s", p.Name)
		}
	})
}

// The same clause on a static and on a mana ability: Elesh Norn leaves a
// teammate's creatures alone, and Fellwar Stone reads no colour off a
// teammate's land. At an Emperor table Elesh Norn also leaves alone an
// opponent out of its controller's range (CR 801.10).
func TestOpponentsPermanentsReadersSkipATeammate(t *testing.T) {
	tables8732(t, func(t *testing.T, g *game.Game, _ map[uuid.UUID]uuid.UUID) {
		me := g.Seats[g.Turn.ActiveSeat]
		big := map[uuid.UUID]uuid.UUID{}
		for _, p := range g.Seats {
			big[p.ID] = bear8732(g, p.ID, 5)
		}
		effectstest.PushCatalogPermanent(g, me.ID, "Elesh Norn, Grand Cenobite", "Legendary Creature — Phyrexian Praetor",
			"958d71ff-c9f7-46f0-96ca-79e7f4d65a16", false)
		stone := effects.DerivedFromOpponentLands()
		g.WithWriteLock(func() {
			g.RecomputeLayersIfStaleLocked()
			for _, p := range g.Seats {
				want := 5
				switch {
				case p.ID == me.ID:
					want = 7
				case g.IsOpponent(me.ID, p.ID) && g.WithinInfluenceLocked(me.ID, p.ID):
					// An opponent out of range is untouched at an
					// Emperor table (CR 801.10, #9146).
					want = 3
				}
				c, _ := g.LookupCardForEffect(big[p.ID])
				if p.ID == me.ID && c.CurrentPower() == 5 {
					t.Fatal("Elesh Norn does nothing: check its oracle id")
				}
				if got := c.CurrentPower(); got != want {
					t.Errorf("seat %s's 5/5 is %d/%d, want power %d", p.Name, got, c.CurrentToughness(), want)
				}
				land := game.Card{Name: "Island", TypeLine: "Basic Land — Island", Controller: p.ID}
				if got := stone(g, land, me.ID); got != g.IsOpponent(me.ID, p.ID) {
					t.Errorf("Fellwar Stone reads seat %s's land: %v", p.Name, got)
				}
			}
		})
	})
}
