package testsl

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// One instruction that destroys, exiles, sacrifices or returns several
// permanents does it to all of them at once (CR 608.2f, #9112). A loop of
// single moves gave a result that depended on the order they stood in.

// "Destroy all" with a Knight Exemplar in the set: the other Knight is
// indestructible as the instruction is carried out, whichever stands first.
func TestDestroyAllReadsIndestructibleBeforeAnyDies(t *testing.T) {
	for _, tc := range []struct {
		name string
		// sweep has seat 0 use the card, up to its ability being on the stack.
		sweep func(t *testing.T, g *game.Game)
	}{
		{"Elspeth, Sun's Champion", func(t *testing.T, g *game.Game) { leaveLoyalty(t, g, "Elspeth, Sun's Champion", 1) }},
		{"Elspeth Tirel", func(t *testing.T, g *game.Game) { leaveLoyalty(t, g, "Elspeth Tirel", 2) }},
		{"Phyrexian Scriptures", func(t *testing.T, g *game.Game) {
			me := g.Seats[0]
			effectstest.Batch01AdvanceToStepOf(t, g, 1, game.StepUpkeep)
			effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
				InstanceID: uuid.New(), Name: "Phyrexian Scriptures", TypeLine: "Enchantment — Saga",
				OracleID: lastHostOracle(t, "Phyrexian Scriptures"), Owner: me.ID, Controller: me.ID,
				Counters: map[string]int{game.CounterLore: 1},
			})
			effectstest.Batch01AdvanceToStepOf(t, g, 0, game.StepPrecombatMain)
		}},
	} {
		for _, exemplarFirst := range []bool{true, false} {
			g := effectstest.NewCatalogGame(t)
			opp := g.Seats[1]
			exemplar := func() uuid.UUID {
				return effectstest.B12Push(g, opp.ID, "Knight Exemplar", "Creature — Human Knight", lastHostOracle(t, "Knight Exemplar"), 4, 4)
			}
			var ex uuid.UUID
			if exemplarFirst {
				ex = exemplar()
			}
			other := effectstest.B12Creature(g, opp.ID, "Other Knight", "Creature — Knight", 4, 4)
			if !exemplarFirst {
				ex = exemplar()
			}
			tc.sweep(t, g)
			effectstest.PassPriorityAroundTable(t, g)
			if lastHostOn(g, ex) {
				t.Fatalf("%s: setup: the Exemplar survived", tc.name)
			}
			if !lastHostOn(g, other) {
				t.Errorf("%s, Exemplar first %v: the other Knight was destroyed, but it was indestructible", tc.name, exemplarFirst)
			}
		}
	}
}

func leaveLoyalty(t *testing.T, g *game.Game, name string, row int) {
	t.Helper()
	me := g.Seats[0]
	walker := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: name, TypeLine: "Legendary Planeswalker — Elspeth", OracleID: lastHostOracle(t, name),
		Owner: me.ID, Controller: me.ID, Counters: map[string]int{game.CounterLoyalty: 6},
	})
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateCatalogAbility(me.ID, walker, row, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
}

// oneEventSettle passes priority until the stack is empty or somebody has to
// choose. Nine triggers are more passes than PassPriorityAroundTable allows.
func oneEventSettle(t *testing.T, g *game.Game) {
	t.Helper()
	for range 200 {
		if effectstest.StackFullyEmpty(g) {
			return
		}
		if err := g.PassPriority(); errors.Is(err, game.ErrChoicePending) {
			return
		} else if err != nil {
			t.Fatal(err)
		}
	}
	t.Fatal("the stack did not empty")
}

// Two watchers that leave together each see both leave (CR 603.10a), so four
// triggers for two permanents and nine for three. One at a time the first
// misses what leaves after it.
func TestPermanentsLeavingTogetherSeeEachOther(t *testing.T) {
	// Each trigger of either watcher gains its controller 1 life.
	cutthroat := func(t *testing.T, g *game.Game, seat *game.Player) uuid.UUID {
		return effectstest.B12Push(g, seat.ID, "Zulaport Cutthroat", "Creature — Human Rogue Ally", lastHostOracle(t, "Zulaport Cutthroat"), 1, 1)
	}
	// "Whenever a token you control leaves the battlefield", on a token.
	nightblade := func(t *testing.T, g *game.Game, seat *game.Player) uuid.UUID {
		return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
			InstanceID: uuid.New(), Name: "Nadier's Nightblade", TypeLine: "Token Creature — Elf Warrior",
			OracleID: lastHostOracle(t, "Nadier's Nightblade"), Power: 1, Toughness: 3, Owner: seat.ID, Controller: seat.ID,
		})
	}
	cast := func(name string) func(*testing.T, *game.Game, []uuid.UUID) {
		return func(t *testing.T, g *game.Game, ids []uuid.UUID) {
			effectstest.CastCatalogSpell(t, g, name, "Sorcery", lastHostOracle(t, name), effectstest.CardTargets(ids...))
		}
	}
	for _, tc := range []struct {
		name    string
		watcher func(*testing.T, *game.Game, *game.Player) uuid.UUID
		n, want int
		do      func(*testing.T, *game.Game, []uuid.UUID)
	}{
		{"Maelstrom Pulse", cutthroat, 2, 4, func(t *testing.T, g *game.Game, ids []uuid.UUID) {
			cast("Maelstrom Pulse")(t, g, ids[:1])
		}},
		{"Violent Ultimatum", cutthroat, 3, 9, cast("Violent Ultimatum")},
		{"Ashes to Ashes", nightblade, 2, 4, cast("Ashes to Ashes")},
		{"Inscription of Insight", nightblade, 2, 4, func(t *testing.T, g *game.Game, ids []uuid.UUID) {
			const name = "Inscription of Insight"
			effectstest.B02cCastModalSpell(t, g, name, "Sorcery", lastHostOracle(t, name), []int{0}, effectstest.CardTargets(ids...))
		}},
		{"Rakdos, Patron of Chaos", cutthroat, 2, 4, func(t *testing.T, g *game.Game, ids []uuid.UUID) {
			const name = "Rakdos, Patron of Chaos"
			opp := g.Seats[1]
			effectstest.B12Push(g, g.Seats[0].ID, name, "Legendary Creature — Demon", lastHostOracle(t, name), 6, 6)
			effectstest.AdvanceTo(t, g, game.StepEnd)
			effectstest.PickPlayer(t, g, g.Seats[0].ID, opp.ID)
			effectstest.PassPriorityAroundTable(t, g)
			c := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceConfirm, opp.ID)
			if c == nil {
				t.Fatalf("setup: the opponent was not asked: %+v", g.PendingChoices)
			}
			if err := g.ResolveConfirm(c.ID, opp.ID, true); err != nil {
				t.Fatal(err)
			}
			effectstest.AnswerChooseCards(t, g, opp.ID, ids...)
		}},
	} {
		g := effectstest.NewCatalogGame(t)
		opp := g.Seats[1]
		var ids []uuid.UUID
		for range tc.n {
			ids = append(ids, tc.watcher(t, g, opp))
		}
		life := opp.Life
		tc.do(t, g, ids)
		oneEventSettle(t, g)
		for _, id := range ids {
			if lastHostOn(g, id) {
				t.Fatalf("%s: setup: a watcher is still there", tc.name)
			}
		}
		if got := opp.Life - life; got != tc.want {
			t.Errorf("%s: %d triggers, want %d", tc.name, got, tc.want)
		}
	}
}

// "For each opponent, put up to one target creature card … onto the
// battlefield": the cards enter together and see each other enter (CR 603.6a).
func TestSepulchralPrimordialsCreaturesSeeEachOtherEnter(t *testing.T) {
	const warden, name = "Soul Warden", "Sepulchral Primordial"
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	var ids []uuid.UUID
	for _, p := range g.Seats[1:3] {
		ids = append(ids, effectstest.PushCatalogGraveyardCard(p, warden, "Creature — Human Cleric", lastHostOracle(t, warden), 1, 1))
	}
	effectstest.CastFromHand(t, g, game.Card{Name: name, TypeLine: "Creature — Avatar", OracleID: lastHostOracle(t, name), Power: 5, Toughness: 4}, game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range ids {
		effectstest.AnswerPickTarget(t, g, id)
	}
	life := me.Life
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountBattlefieldNamed(g, me.ID, warden); n != 2 {
		t.Fatalf("setup: %d Soul Wardens, want 2", n)
	}
	if got := me.Life - life; got != 2 {
		t.Errorf("gained %d life, want 2: each Warden sees the other enter", got)
	}
}
