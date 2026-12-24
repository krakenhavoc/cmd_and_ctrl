package legal_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/actions"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// up_to_one_target_test.go — #7651: a trigger's "up to one target" prompt
// can be answered with no target, and the enumerator offers that answer
// after the candidates, marked as the one the engine always takes.

const (
	oracleHazelsBrewmaster = "e8180024-1979-4677-9a0d-e08d4b7c825a"
	oracleChupacabra7651   = "7b459306-149b-4f43-abc1-2dd70c748c0e"
)

// brewmasterPrompt casts Hazel's Brewmaster for the active seat with n
// cards in its graveyard and passes until the trigger asks for its target.
func brewmasterPrompt(t *testing.T, g *game.Game, n int) (*game.Player, []uuid.UUID) {
	t.Helper()
	active := g.Seats[g.Turn.ActiveSeat]
	clearHand(active)
	brew := handCard(active, game.Card{
		Name: "Hazel's Brewmaster", TypeLine: "Creature — Squirrel Warlock",
		OracleID: oracleHazelsBrewmaster, ManaCost: "{3}{B}", Power: 3, Toughness: 4,
	})
	var ids []uuid.UUID
	for i := 0; i < n; i++ {
		c := creature("Fallen "+string(rune('A'+i)), "{4}{B}", 5, 5)
		c.InstanceID, c.Owner, c.Controller = uuid.New(), active.ID, active.ID
		active.Graveyard.PushTop(c)
		ids = append(ids, c.InstanceID)
	}
	lands(g, active, "Swamp", "Swamp", 4)
	advanceTo(t, g, game.StepPrecombatMain)
	if err := g.CastSpell(active.ID, brew, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("cast Hazel's Brewmaster: %v", err)
	}
	for i := 0; i < 8 && len(g.PendingChoices) == 0; i++ {
		if err := g.PassPriority(); err != nil {
			t.Fatal(err)
		}
	}
	if len(g.PendingChoices) == 0 || g.PendingChoices[0].Kind != game.PendingChoicePickTarget {
		t.Fatal("expected the Brewmaster's pick_target prompt")
	}
	return active, ids
}

func TestUpToOneTargetPromptOffersNoTarget(t *testing.T) {
	for _, n := range []int{1, 3} {
		g := newTable(t)
		active, ids := brewmasterPrompt(t, g, n)
		moves := legal.EnumerateFor(g, active.ID)
		if len(moves) != n+1 {
			t.Fatalf("%d candidates: %d answers offered, want one each and one with no target: %v", n, len(moves), labels(moves))
		}
		for i, m := range moves {
			got := answerTargets(t, m)
			if i < n {
				if len(got) != 1 || !slices.Contains(ids, got[0]) || m.AlwaysLegal {
					t.Errorf("answer %d is %q (always legal %v), want the candidate itself", i, m.Label, m.AlwaysLegal)
				}
				continue
			}
			if len(got) != 0 || !m.AlwaysLegal || !strings.HasSuffix(m.Label, ": choose no target") {
				t.Errorf("last answer is %q (%d targets, always legal %v), want the one with no target", m.Label, len(got), m.AlwaysLegal)
			}
		}
		dispatchAll(t, g, active.ID, moves)
	}
}

// The no-target answer goes through the action the client and the bot
// send. The rest of the ability still resolves: the card stays and the
// Food is made.
func TestUpToOneTargetAnsweredWithNoTarget(t *testing.T) {
	g := newTable(t)
	active, ids := brewmasterPrompt(t, g, 1)
	moves := legal.EnumerateFor(g, active.ID)
	last := moves[len(moves)-1]
	if err := actions.Dispatch(g, actions.Action{Type: actions.Type(last.Type), Player: last.Player, Caller: active.ID, Params: last.Params}); err != nil {
		t.Fatalf("%q refused: %v", last.Label, err)
	}
	if len(g.PendingChoices) != 0 {
		t.Fatalf("the prompt is still open: %+v", g.PendingChoices[0])
	}
	food := func() bool {
		for _, c := range g.Battlefield.Cards {
			if c.Name == "Food" && c.Controller == active.ID {
				return true
			}
		}
		return false
	}
	for i := 0; i < 8 && !food(); i++ {
		if err := g.PassPriority(); err != nil {
			t.Fatal(err)
		}
	}
	if !food() {
		t.Error("the ability with no target made no Food")
	}
	if len(active.Graveyard.Cards) != 1 || active.Graveyard.Cards[0].InstanceID != ids[0] {
		t.Error("the card left the graveyard with no target chosen")
	}
}

// A trigger that needs its target offers no way out of it.
func TestARequiredTargetPromptOffersOnlyCandidates(t *testing.T) {
	g := newTable(t)
	active := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	clearHand(active)
	chupa := handCard(active, game.Card{
		Name: "Ravenous Chupacabra", TypeLine: "Creature — Beast Horror",
		OracleID: oracleChupacabra7651, ManaCost: "{2}{B}{B}", Power: 2, Toughness: 2,
	})
	lands(g, active, "Swamp", "Swamp", 4)
	bear := battlefieldCard(g, opp, creature("Bear", "{1}{G}", 2, 2))
	advanceTo(t, g, game.StepPrecombatMain)
	if err := g.CastSpell(active.ID, chupa, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 8 && len(g.PendingChoices) == 0; i++ {
		if err := g.PassPriority(); err != nil {
			t.Fatal(err)
		}
	}
	moves := legal.EnumerateFor(g, active.ID)
	if len(moves) != 1 || moves[0].Kind != legal.KindChoice || !slices.Contains(answerTargets(t, moves[0]), bear) {
		t.Fatalf("answers = %v, want the Bear alone", labels(moves))
	}
}
