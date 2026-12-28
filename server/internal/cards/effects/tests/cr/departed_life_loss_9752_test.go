package testscr

import (
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// departed_life_loss_9752_test.go — #9752: "a player lost life this turn" and
// its like still find a player who has left the game since (CR 800.4i),
// however they left.

// axeThen9752 has seat 0 cast Lava Axe at opp, who then is still in the game,
// has died to it, or concedes.
func axeThen9752(t *testing.T, g *game.Game, opp *game.Player, how string) {
	t.Helper()
	life := 40
	if how == "dies" {
		life = 5
	}
	g.WithWriteLock(func() { opp.Life = life })
	effectstest.CastCatalogSpell(t, g, "Lava Axe", "Sorcery", effectstest.OracleByName("Lava Axe"),
		[]game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
	effectstest.PassPriorityAroundTable(t, g)
	if how == "concedes" {
		if err := g.Concede(opp.ID); err != nil {
			t.Fatal(err)
		}
	}
	if opp.Eliminated != (how != "survives") {
		t.Fatalf("setup: %s, but eliminated is %v", how, opp.Eliminated)
	}
}

func eachDeparture9752(t *testing.T, run func(t *testing.T, how string)) {
	for _, how := range []string{"survives", "dies", "concedes"} {
		t.Run(how, func(t *testing.T) { run(t, how) })
	}
}

func named9752(g *game.Game, name string) int {
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Name == name {
			n++
		}
	}
	return n
}

func TestEndStepReadersCountAPlayerWhoLeftAfterLosingLife(t *testing.T) {
	for _, c := range []struct {
		name, typeLine string
		got            func(g *game.Game, me *game.Player, src uuid.UUID, hand int) int
	}{
		{"Knight of the Ebon Legion", "Creature — Vampire Knight", func(g *game.Game, _ *game.Player, src uuid.UUID, _ int) int {
			return effectstest.CountersOn(g, src, game.CounterPlusOne)
		}},
		{"Y'shtola, Night's Blessed", "Legendary Creature — Cat Warlock", func(_ *game.Game, me *game.Player, _ uuid.UUID, hand int) int {
			return me.Hand.Size() - hand
		}},
		{"Strefan, Maurer Progenitor", "Legendary Creature — Vampire Noble", func(g *game.Game, _ *game.Player, _ uuid.UUID, _ int) int {
			return named9752(g, "Blood")
		}},
		{"Reaper's Scythe", "Artifact — Equipment", func(g *game.Game, _ *game.Player, src uuid.UUID, _ int) int {
			return effectstest.CountersOn(g, src, "soul")
		}},
		{"Teysa, Opulent Oligarch", "Legendary Creature — Human Advisor", func(g *game.Game, _ *game.Player, _ uuid.UUID, _ int) int {
			return named9752(g, "Clue")
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			eachDeparture9752(t, func(t *testing.T, how string) {
				g := effectstest.NewCatalogGame(t)
				me := g.Seats[0]
				src := effectstest.PushCatalogPermanent(g, me.ID, c.name, c.typeLine, effectstest.OracleByName(c.name), false)
				axeThen9752(t, g, g.Seats[1], how)
				hand := me.Hand.Size()
				effectstest.AdvanceToStepOf(t, g, 0, game.StepEnd)
				effectstest.PassPriorityAroundTable(t, g)
				if n := c.got(g, me, src, hand); n != 1 {
					t.Errorf("one player lost 5 life this turn: got %d, want 1", n)
				}
			})
			t.Run("concedes having lost none", func(t *testing.T) {
				g := effectstest.NewCatalogGame(t)
				me := g.Seats[0]
				src := effectstest.PushCatalogPermanent(g, me.ID, c.name, c.typeLine, effectstest.OracleByName(c.name), false)
				effectstest.AdvanceToMain(t, g)
				if err := g.Concede(g.Seats[1].ID); err != nil {
					t.Fatal(err)
				}
				hand := me.Hand.Size()
				effectstest.AdvanceToStepOf(t, g, 0, game.StepEnd)
				effectstest.PassPriorityAroundTable(t, g)
				if n := c.got(g, me, src, hand); n != 0 {
					t.Errorf("leaving the game is not losing life: got %d, want 0", n)
				}
			})
		})
	}
}

// Davros's Dalek counts the opponent who left; the villainous choice goes
// only to one still in the game.
func TestDavrosCountsAnOpponentWhoLeftButAsksOnlyThoseInTheGame(t *testing.T) {
	for _, how := range []string{"dies", "concedes"} {
		for _, another := range []bool{false, true} {
			g := effectstest.NewCatalogGame(t)
			me, other := g.Seats[0], g.Seats[2]
			effectstest.PushCatalogPermanent(g, me.ID, "Davros, Dalek Creator", "Legendary Artifact Creature — Alien Scientist",
				effectstest.OracleByName("Davros, Dalek Creator"), false)
			axeThen9752(t, g, g.Seats[1], how)
			if another {
				g.WithWriteLock(func() { _ = g.ChangePlayerLifeForEffect(uuid.Nil, other.ID, -3) })
			}
			effectstest.AdvanceToStepOf(t, g, 0, game.StepEnd)
			effectstest.PassPriorityAroundTable(t, g)
			if n := named9752(g, "Dalek"); n != 1 {
				t.Errorf("%s, another loser %v: %d Daleks, want 1", how, another, n)
			}
			var asked []uuid.UUID
			for _, c := range g.PendingChoices {
				asked = append(asked, c.Chooser)
			}
			if another && (len(asked) != 1 || asked[0] != other.ID) || !another && len(asked) != 0 {
				t.Errorf("%s, another loser %v: asked %v", how, another, asked)
			}
		}
	}
}

func TestBelbeAndGevCountAnOpponentWhoLeft(t *testing.T) {
	eachDeparture9752(t, func(t *testing.T, how string) {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.PushCatalogPermanent(g, me.ID, "Belbe, Corrupted Observer", "Legendary Creature — Phyrexian Zombie Elf",
			effectstest.OracleByName("Belbe, Corrupted Observer"), false)
		effectstest.PushCatalogPermanent(g, me.ID, "Gev, Scaled Scorch", "Legendary Creature — Lizard Mercenary",
			effectstest.OracleByName("Gev, Scaled Scorch"), false)
		axeThen9752(t, g, g.Seats[1], how)
		bear := effectstest.CastCatalogSpell(t, g, "Grizzly Bears", "Creature — Bear", effectstest.OracleByName("Grizzly Bears"), nil)
		effectstest.PassPriorityAroundTable(t, g)
		if n := effectstest.CountersOn(g, bear, game.CounterPlusOne); n != 1 {
			t.Errorf("Gev: %d counters, want 1", n)
		}
		effectstest.AdvanceToStepOf(t, g, 0, game.StepPostcombatMain)
		g.WithWriteLock(func() { me.ManaPool = nil })
		effectstest.PassPriorityAroundTable(t, g)
		if n := me.ManaPool.Total(); n != 2 {
			t.Errorf("Belbe: %d mana, want {C}{C}", n)
		}
	})
}

func TestNeedlebiteTrapCountsAnOpponentWhoLeftAfterGainingLife(t *testing.T) {
	eachDeparture9752(t, func(t *testing.T, how string) {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.AdvanceToMain(t, g)
		g.WithWriteLock(func() { _ = g.ChangePlayerLifeForEffect(uuid.Nil, opp.ID, 3) })
		axeThen9752(t, g, opp, how)
		effectstest.FloatMana(t, g, me, "{B}")
		trap := effectstest.PushCatalogHandCard(me, "Needlebite Trap", "Instant — Trap", effectstest.OracleByName("Needlebite Trap"))
		if err := g.CastSpell(me.ID, trap, game.CastSpellParams{Strict: true, AlternativeCost: "trap",
			Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: g.Seats[2].ID}}}); err != nil {
			t.Errorf("an opponent gained life this turn, so {B} pays for the Trap: %v", err)
		}
	})
}

// The tally is stamped for the turn after even when its player has gone, on
// another player's turn or in the middle of their own.
func TestFeastOnTheFallenCountsAnOpponentWhoLeftLastTurn(t *testing.T) {
	feast := func(t *testing.T) (*game.Game, uuid.UUID) {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.PushCatalogPermanent(g, me.ID, "Feast on the Fallen", "Enchantment", effectstest.OracleByName("Feast on the Fallen"), false)
		return g, effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	}
	counters := func(t *testing.T, g *game.Game, bear uuid.UUID, seat int) {
		t.Helper()
		me := g.Seats[0]
		effectstest.AdvanceToStepOf(t, g, seat, game.StepUpkeep)
		if effectstest.LatestPickTarget(g, me.ID) == nil {
			t.Fatal("an opponent lost life last turn: Feast on the Fallen did not trigger")
		}
		effectstest.PickCard(t, g, me.ID, bear)
		effectstest.PassPriorityAroundTable(t, g)
		if n := effectstest.CountersOn(g, bear, game.CounterPlusOne); n != 1 {
			t.Errorf("%d counters, want 1", n)
		}
	}
	eachDeparture9752(t, func(t *testing.T, how string) {
		g, bear := feast(t)
		axeThen9752(t, g, g.Seats[2], how)
		counters(t, g, bear, 1)
	})
	t.Run("concedes in their own turn", func(t *testing.T) {
		g, bear := feast(t)
		effectstest.AdvanceToStepOf(t, g, 1, game.StepPrecombatMain)
		g.WithWriteLock(func() { _ = g.ChangePlayerLifeForEffect(uuid.Nil, g.Seats[1].ID, -2) })
		if err := g.Concede(g.Seats[1].ID); err != nil {
			t.Fatal(err)
		}
		counters(t, g, bear, 2)
	})
}

// teamTable9752 is a started team game in its first main phase, with each
// player having lost 3 life.
func teamTable9752(t *testing.T, seats int, patch game.SettingsPatch) *game.Game {
	t.Helper()
	g := game.NewGame()
	if err := g.UpdateSettings(uuid.Nil, patch); err != nil {
		t.Fatal(err)
	}
	for i := range seats {
		deck := make([]game.Card, 20)
		for j := range deck {
			deck[j] = game.NewCard("basic-filler", uuid.Nil)
		}
		if _, err := g.AddPlayer(string(rune('A'+i)), deck); err != nil {
			t.Fatal(err)
		}
	}
	if err := g.Start(rand.New(rand.NewPCG(11, 22))); err != nil {
		t.Fatal(err)
	}
	for i := range g.Seats {
		if err := g.KeepHand(g.Seats[(g.StartingSeat+i)%seats].ID); err != nil {
			t.Fatal(err)
		}
	}
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() {
		for _, p := range g.Seats {
			if err := g.ChangePlayerLifeForEffect(uuid.Nil, p.ID, -3); err != nil {
				t.Fatal(err)
			}
		}
	})
	return g
}

// wantLosers9752 checks who counts for `you`: every opponent, gone or not,
// and never a teammate.
func wantLosers9752(t *testing.T, g *game.Game, you uuid.UUID, opponents int) {
	t.Helper()
	g.WithWriteLock(func() {
		if n := effects.OpponentsWhoLostLifeThisTurn(g, you, 3); n != opponents {
			t.Errorf("%d opponents lost 3 life, want %d", n, opponents)
		}
		if n := effects.OpponentLifeLostThisTurn(g, you); n != 3*opponents {
			t.Errorf("opponents lost %d life in all, want %d", n, 3*opponents)
		}
		if n := effects.PlayersWhoLostLifeThisTurn(g, 3); n != len(g.Seats) {
			t.Errorf("%d players lost 3 life, want %d", n, len(g.Seats))
		}
	})
}

// A Two-Headed Giant team leaves together (CR 810.8a), which ends the game
// with two teams: neither member of mine is ever my opponent.
func TestDepartedTeamsAtATwoHeadedGiantTable(t *testing.T) {
	on := true
	for _, mine := range []bool{false, true} {
		g := teamTable9752(t, 4, game.SettingsPatch{TwoHeadedGiant: &on})
		you := g.Seats[0]
		var leaver *game.Player
		for _, p := range g.Seats[1:] {
			if g.AreTeammates(you.ID, p.ID) == mine {
				leaver = p
			}
		}
		if err := g.Concede(leaver.ID); err != nil {
			t.Fatal(err)
		}
		if you.Eliminated != mine {
			t.Fatalf("setup: my team left %v, want %v", you.Eliminated, mine)
		}
		wantLosers9752(t, g, you.ID, 2)
	}
}

// At a table of three Emperor teams a teammate can leave alone, and a whole
// team can go out with the game going on.
func TestDepartedPlayersAtAThreeTeamEmperorTable(t *testing.T) {
	on, size, teams := true, 3, 3
	for _, who := range []string{"a teammate", "an opposing general", "a whole opposing team"} {
		t.Run(who, func(t *testing.T) {
			g := teamTable9752(t, size*teams, game.SettingsPatch{Casual: &on, Emperor: &on, EmperorTeamSize: &size, EmperorTeams: &teams})
			var you, leaver *game.Player
			for _, p := range g.Seats {
				if g.IsEmperorLocked(p) {
					if you == nil {
						you = p
					}
				}
			}
			for _, p := range g.Seats {
				if p.ID == you.ID {
					continue
				}
				mate := g.AreTeammates(you.ID, p.ID)
				if mate == (who == "a teammate") && g.IsEmperorLocked(p) == (who == "a whole opposing team") {
					leaver = p
				}
			}
			if err := g.Concede(leaver.ID); err != nil {
				t.Fatal(err)
			}
			gone := 0
			for _, p := range g.Seats {
				if p.Eliminated {
					gone++
				}
			}
			want := 1
			if who == "a whole opposing team" {
				want = size
			}
			if gone != want || g.State != game.StateActive {
				t.Fatalf("setup: %d players left, want %d; state %v", gone, want, g.State)
			}
			wantLosers9752(t, g, you.ID, size*(teams-1))
		})
	}
}
