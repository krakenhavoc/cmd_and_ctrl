package testsds

import (
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// edict_team_9940_test.go — #9940. "Each opponent sacrifices" reads CR
// 102.3's opponent: at a Two-Headed Giant or Emperor table a teammate is
// not one. Dictate of Erebos's trigger used to ask every other player,
// so a teammate sacrificed to its own side's edict.

// newTwoHeadedGiantCatalogGame is NewCatalogGame at a Two-Headed Giant
// table, in the first team's precombat main phase.
func newTwoHeadedGiantCatalogGame(t *testing.T) *game.Game {
	t.Helper()
	g := game.NewGame()
	for i := 0; i < 4; i++ {
		deck := make([]game.Card, 20)
		for j := range deck {
			deck[j] = game.NewCard("basic-filler", uuid.Nil)
		}
		if _, err := g.AddPlayer(string(rune('A'+i)), deck); err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
	}
	on := true
	if err := g.UpdateSettings(uuid.Nil, game.SettingsPatch{TwoHeadedGiant: &on}); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	if err := g.Start(rand.New(rand.NewPCG(11, 22))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatalf("KeepHand: %v", err)
		}
	}
	effectstest.AdvanceToMain(t, g)
	return g
}

// dictateEdictAsks puts Dictate of Erebos, a creature to die and one bear
// (and a spare) per other seat onto the battlefield under `me`, kills the creature, and
// answers every sacrifice prompt the trigger raises. It returns the
// players who were asked, and each other seat's bear.
func dictateEdictAsks(t *testing.T, g *game.Game, me *game.Player) (asked map[uuid.UUID]bool, bears map[uuid.UUID]uuid.UUID) {
	t.Helper()
	effectstest.PushCatalogPermanent(g, me.ID, "Dictate of Erebos", "Enchantment", effectstest.DictateOfErebosOracle, false)
	fodder := effectstest.PushCatalogPermanent(g, me.ID, "Doomed Traveler", "Creature — Human Soldier", "", false)
	bears = map[uuid.UUID]uuid.UUID{}
	for _, p := range g.Seats {
		if p.ID != me.ID {
			bears[p.ID] = effectstest.PushCatalogPermanent(g, p.ID, "Their Bear", "Creature — Bear", "", false)
			// A second creature, so the choice is a real prompt.
			effectstest.PushCatalogPermanent(g, p.ID, "Their Spare", "Creature — Bear", "", false)
		}
	}
	g.WithWriteLock(func() { _ = g.SacrificePermanentForEffect(fodder) })
	effectstest.PassPriorityAroundTable(t, g)

	asked = map[uuid.UUID]bool{}
	for range len(g.Seats) {
		var c *game.PendingChoice
		for _, p := range g.Seats {
			if c = effectstest.SacrificeChoiceFor(g, p.ID); c != nil {
				break
			}
		}
		if c == nil {
			break
		}
		asked[c.Chooser] = true
		effectstest.AnswerSacrifice(t, g, c.Chooser, bears[c.Chooser])
	}
	effectstest.PassPriorityAroundTable(t, g)
	return asked, bears
}

// checkOnlyOpponentsSacrificed fails unless exactly `me`'s opponents were
// asked and lost their bear, and every teammate kept theirs.
func checkOnlyOpponentsSacrificed(t *testing.T, g *game.Game, me *game.Player, asked map[uuid.UUID]bool, bears map[uuid.UUID]uuid.UUID, reaches func(uuid.UUID) bool) {
	t.Helper()
	var opponents, mates int
	for _, p := range g.Seats {
		if p.ID == me.ID {
			continue
		}
		_, alive := effectstest.BattlefieldCard(g, bears[p.ID])
		if g.IsOpponent(me.ID, p.ID) {
			if !reaches(p.ID) {
				continue
			}
			opponents++
			if !asked[p.ID] || alive {
				t.Errorf("opponent %s: asked %v, bear alive %v; want asked and sacrificed", p.Name, asked[p.ID], alive)
			}
			continue
		}
		mates++
		if asked[p.ID] || !alive {
			t.Errorf("teammate %s: asked %v, bear alive %v; want never asked (CR 102.3)", p.Name, asked[p.ID], alive)
		}
	}
	if opponents == 0 || mates == 0 {
		t.Fatalf("table has %d opponents and %d teammates in reach; the test needs both", opponents, mates)
	}
}

// TestDictateOfErebosSparesTeammateAt2HG: at a Two-Headed Giant table the
// trigger asks both opponents and leaves the teammate's creature alone.
func TestDictateOfErebosSparesTeammateAt2HG(t *testing.T) {
	g := newTwoHeadedGiantCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	asked, bears := dictateEdictAsks(t, g, me)
	checkOnlyOpponentsSacrificed(t, g, me, asked, bears, func(uuid.UUID) bool { return true })
}

// TestDictateOfErebosSparesTeammatesAtEmperor: at an Emperor table the
// emperor's trigger asks only the opponents in its range of influence
// (CR 801.10) and none of the emperor's teammates.
func TestDictateOfErebosSparesTeammatesAtEmperor(t *testing.T) {
	g := effectstest.NewEmperorCatalogGame(t)
	me := g.Seats[1] // team 1's emperor
	asked, bears := dictateEdictAsks(t, g, me)
	// Seat 4, three seats away, is out of an emperor's range of 2.
	far := g.Seats[4].ID
	checkOnlyOpponentsSacrificed(t, g, me, asked, bears, func(id uuid.UUID) bool { return id != far })
}

// TestDictateOfErebosAsksEveryOtherPlayerInFreeForAll: without teams
// every other player is an opponent, as before.
func TestDictateOfErebosAsksEveryOtherPlayerInFreeForAll(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	asked, bears := dictateEdictAsks(t, g, me)
	for _, p := range g.Seats[1:] {
		if _, alive := effectstest.BattlefieldCard(g, bears[p.ID]); !asked[p.ID] || alive {
			t.Errorf("%s: asked %v, bear alive %v; want asked and sacrificed", p.Name, asked[p.ID], alive)
		}
	}
	if len(asked) != 3 {
		t.Errorf("asked %d players, want the 3 others", len(asked))
	}
}

// TestGravePactStillAsksTeammateAt2HG: "each other player" is not "each
// opponent", so Grave Pact still reaches the teammate.
func TestGravePactStillAsksTeammateAt2HG(t *testing.T) {
	g := newTwoHeadedGiantCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.PushCatalogPermanent(g, me.ID, "Grave Pact", "Enchantment", effectstest.GravePactOracle, false)
	fodder := effectstest.PushCatalogPermanent(g, me.ID, "Doomed Traveler", "Creature — Human Soldier", "", false)
	var mate *game.Player
	for _, p := range g.Seats {
		if g.AreTeammates(me.ID, p.ID) {
			mate = p
		}
	}
	if mate == nil {
		t.Fatal("no teammate")
	}
	bear := effectstest.PushCatalogPermanent(g, mate.ID, "Mate's Bear", "Creature — Bear", "", false)
	effectstest.PushCatalogPermanent(g, mate.ID, "Mate's Spare", "Creature — Bear", "", false)
	for _, p := range g.Seats {
		if g.IsOpponent(me.ID, p.ID) {
			effectstest.PushCatalogPermanent(g, p.ID, "Their Bear", "Creature — Bear", "", false)
		}
	}
	g.WithWriteLock(func() { _ = g.SacrificePermanentForEffect(fodder) })
	effectstest.PassPriorityAroundTable(t, g)
	// One player is asked at a time (APNAP); answer until the teammate is.
	for range len(g.Seats) {
		if effectstest.SacrificeChoiceFor(g, mate.ID) != nil {
			break
		}
		var c *game.PendingChoice
		for _, p := range g.Seats {
			if c = effectstest.SacrificeChoiceFor(g, p.ID); c != nil {
				break
			}
		}
		if c == nil {
			break
		}
		effectstest.AnswerSacrifice(t, g, c.Chooser, effectstest.SacrificeOptions(c)[0])
	}
	if effectstest.SacrificeChoiceFor(g, mate.ID) == nil {
		t.Fatal("Grave Pact did not ask the teammate: \"each other player\" includes them")
	}
	effectstest.AnswerSacrifice(t, g, mate.ID, bear)
}
