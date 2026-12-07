package testsg

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// hidden_picks_cards_test.go — S8-21 (#6479): the cards built on the
// secret choice round and the hidden-pick helpers. Every answer is made
// through the engine's own prompts.

const (
	hiddenCulprit = "9b7d76c6-82a1-4c4a-96ed-ee47f0859c10"
)

func TestHiddenPickCardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		hiddenCulprit: "Identify the Culprit",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// --- Identify the Culprit ---------------------------------------------

func culpritBoard(t *testing.T) (*game.Game, *game.Player, *game.Player, uuid.UUID, uuid.UUID, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	a := effectstest.B12Creature(g, opp.ID, "Suspect Alpha", "Creature — Human", 2, 2)
	b := effectstest.B12Creature(g, opp.ID, "Suspect Beta", "Creature — Human", 2, 2)
	effectstest.B12Creature(g, me.ID, "My Witness", "Creature — Human", 1, 1)
	spell := effectstest.B12PlayFromHand(t, g, "Identify the Culprit", "Sorcery", hiddenCulprit, game.CastSpellParams{
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}},
	})
	effectstest.PassPriorityAroundTable(t, g)
	return g, me, opp, a, b, spell
}

func TestIdentifyTheCulpritWrongGuessExilesTheChosenCreature(t *testing.T) {
	g, me, opp, a, b, spell := culpritBoard(t)
	pick := effectstest.BallotFor(g, me.ID)
	if pick == nil {
		t.Fatalf("no secret pick for the caster: %+v", g.PendingChoices)
	}
	if len(pick.PickOptions) != 2 {
		t.Fatalf("offered %d creatures, want only the opponent's two", len(pick.PickOptions))
	}
	effectstest.VoteFor(t, g, me.ID, "Suspect Beta")
	effectstest.VoteFor(t, g, opp.ID, "Suspect Alpha")
	effectstest.PassPriorityAroundTable(t, g)
	if z := g.FindCardZoneForEffect(b); z == nil || z.Kind != game.ZoneExile {
		t.Errorf("the chosen creature was not exiled: %+v", z)
	}
	if z := g.FindCardZoneForEffect(a); z == nil || z.Kind != game.ZoneBattlefield {
		t.Errorf("the guessed creature moved: %+v", z)
	}
	if z := g.FindCardZoneForEffect(spell); z == nil || z.Kind != game.ZoneGraveyard {
		t.Errorf("the spell went to %+v, want the graveyard", z)
	}
}

func TestIdentifyTheCulpritRightGuessReturnsItAndBansItThisTurn(t *testing.T) {
	g, me, opp, a, b, spell := culpritBoard(t)
	effectstest.VoteFor(t, g, me.ID, "Suspect Alpha")
	effectstest.VoteFor(t, g, opp.ID, "Suspect Alpha")
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{a, b} {
		if z := g.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneBattlefield {
			t.Errorf("a creature left the battlefield on a right guess: %+v", z)
		}
	}
	if !me.Hand.Contains(spell) {
		t.Fatalf("a right guess did not return the spell to its owner's hand")
	}
	err := g.CastSpell(me.ID, spell, game.CastSpellParams{Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}})
	if !errors.Is(err, game.ErrCantCast) {
		t.Fatalf("recasting it this turn: got %v, want a cast refusal", err)
	}
	// The ban ends with the turn.
	effectstest.AdvanceToNextSeatsTurn(t, g)
	var gate error
	g.ReadSnapshot(func() {
		c, _ := g.LookupCardForEffect(spell)
		gate = g.CastGateLocked(me.ID, c, game.ZoneHand, game.CastSpellParams{})
	})
	if gate != nil {
		t.Errorf("the ban outlived the turn: %v", gate)
	}
}

func TestIdentifyTheCulpritWithNoCreatureDoesNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	spell := effectstest.B12PlayFromHand(t, g, "Identify the Culprit", "Sorcery", hiddenCulprit, game.CastSpellParams{
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}},
	})
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.BallotFor(g, me.ID) != nil {
		t.Fatal("a pick was asked with no creature to choose")
	}
	if z := g.FindCardZoneForEffect(spell); z == nil || z.Kind != game.ZoneGraveyard {
		t.Errorf("the spell went to %+v, want the graveyard", z)
	}
}
