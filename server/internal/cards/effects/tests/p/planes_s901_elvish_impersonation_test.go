package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// planes_s901_elvish_impersonation_test.go — S82 seam S9-01 (#6479): the
// Elvish Impersonation Contest plane and phenomenon make Elvish
// Impersonators tokens their text defines, each rolling its base power and
// toughness as it enters; the plane's chaos makes one a 6/6 and gives its
// controller a Treasure.

var (
	s901Contest    = effectstest.PlaneFixture{Oracle: "23a1cd82-75bc-4e3b-bbab-8a1ca9b9be88", Name: "Elvish Impersonation Contest", TypeLine: "Plane — Las Vegas"}
	s901ContestPhe = effectstest.PlaneFixture{Oracle: "55e61466-eda1-4079-95e7-05cf3a20f48f", Name: "Elvish Impersonation Contest (Phenomenon)", TypeLine: "Phenomenon"}
)

func TestS901ElvishImpersonationContestsAreRegisteredFull(t *testing.T) {
	requirePlaneRegisteredFull(t, s901Contest, s901ContestPhe)
	if effects.SelfDefinedTokens["Elvish Impersonators"] == "" {
		t.Error("Elvish Impersonators is not recorded as a self-defined token")
	}
}

// s901Impersonators lists the Elvish Impersonators tokens on the battlefield.
func s901Impersonators(g *game.Game) []game.Card {
	var out []game.Card
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Elvish Impersonators" && c.IsToken() {
			out = append(out, c)
		}
	}
	return out
}

// s901RolledBase checks a token's base P/T are the two d6 results its
// entry rolled (the last two d6 roll events from it).
func s901RolledBase(t *testing.T, g *game.Game, tok game.Card) {
	t.Helper()
	var rolls []int
	for _, ev := range effectstest.RollEventsOf(g) {
		if ev.Source == tok.InstanceID && ev.Sides == 6 {
			rolls = append(rolls, ev.Amount)
		}
	}
	if len(rolls) != 2 {
		t.Fatalf("%d d6 rolls from the token, want 2", len(rolls))
	}
	if p, tough := effectstest.PtOf(t, g, tok.InstanceID); p != rolls[0] || tough != rolls[1] {
		t.Errorf("the token is %d/%d, rolled %v", p, tough, rolls)
	}
}

func TestS901ElvishImpersonationContestMakesARollingTokenOnPlaneswalkAndUpkeep(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, s901Contest)
	effectstest.AdvanceToMain(t, g)
	me := f196Me(g)
	planeswalkToPlane(t, g, s901Contest.Oracle)
	f196Settle(t, g, me.ID, uuid.Nil, false)
	toks := s901Impersonators(g)
	if len(toks) != 1 {
		t.Fatalf("%d Elvish Impersonators after planeswalking here, want 1", len(toks))
	}
	tok := toks[0]
	if tok.Controller != me.ID || !tok.HasColor("G") || len(tok.Colors) != 1 || !tok.HasSubtype("Elf") || !tok.IsCreature() ||
		tok.ManaCost != "{3}{G}" || tok.ManaValue() != 4 {
		t.Errorf("the token is %+v", tok)
	}
	s901RolledBase(t, g, tok)

	next := effectstest.ToNextUpkeep(t, g)
	f196Settle(t, g, next.ID, uuid.Nil, false)
	if n := len(s901Impersonators(g)); n != 2 {
		t.Errorf("%d Elvish Impersonators after the next planar controller's upkeep, want 2", n)
	}
}

func TestS901ElvishImpersonationContestChaosMakesASixSixAndATreasure(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, s901Contest)
	effectstest.AdvanceToMain(t, g)
	me, opp := f196Me(g), f196Opp(g)
	theirs := effectstest.B12Creature(g, opp.ID, "Elvish Impersonators", "Creature — Elves", 1, 2)
	other := effectstest.B12Creature(g, me.ID, "Llanowar Elves", "Creature — Elf Druid", 1, 1)
	treasures := effectstest.CountTreasures(g, opp.ID)
	mine := effectstest.CountTreasures(g, me.ID)
	rollChaos(t, g, me.ID)
	var pick *game.PendingChoice
	for i := 0; i < 10 && pick == nil; i++ {
		for _, c := range g.PendingChoices {
			if c != nil && c.Kind == game.PendingChoicePickTarget {
				pick = c
			}
		}
		if pick == nil {
			effectstest.PassPriorityAroundTable(t, g)
		}
	}
	if pick == nil {
		t.Fatal("no target prompt for the chaos ability")
	}
	if err := g.ResolvePickTargets(pick.ID, pick.Chooser, []game.TargetRef{{Kind: game.TargetCard, ID: other}}); err == nil {
		t.Fatal("an Elf not named Elvish Impersonators was a legal target")
	}
	if err := g.ResolvePickTargets(pick.ID, pick.Chooser, []game.TargetRef{{Kind: game.TargetCard, ID: theirs}}); err != nil {
		t.Fatalf("target: %v", err)
	}
	f196Settle(t, g, me.ID, uuid.Nil, false)
	if p, tough := effectstest.PtOf(t, g, theirs); p != 6 || tough != 6 {
		t.Errorf("the target is %d/%d, want 6/6", p, tough)
	}
	if got := effectstest.CountTreasures(g, opp.ID); got != treasures+1 {
		t.Errorf("the target's controller has %d Treasures, want %d", got, treasures+1)
	}
	if got := effectstest.CountTreasures(g, me.ID); got != mine {
		t.Errorf("the planar controller got a Treasure")
	}
	// It lasts past the turn.
	effectstest.ToNextUpkeep(t, g)
	if p, tough := effectstest.PtOf(t, g, theirs); p != 6 || tough != 6 {
		t.Errorf("next turn the target is %d/%d, want 6/6", p, tough)
	}
}

func TestS901ElvishImpersonationContestPhenomenonGivesEveryoneATokenAndYouTheCrown(t *testing.T) {
	g, _ := encounterPhenomenon(t, s901ContestPhe)
	me := f196Me(g)
	resolveEncounter(t, g, s901ContestPhe)
	f196Settle(t, g, me.ID, uuid.Nil, false)
	toks := s901Impersonators(g)
	if len(toks) != len(g.Seats) {
		t.Fatalf("%d Elvish Impersonators, want one per player (%d)", len(toks), len(g.Seats))
	}
	owners := map[uuid.UUID]bool{}
	for _, tok := range toks {
		owners[tok.Controller] = true
		if !tok.HasColor("G") || len(tok.Colors) != 1 || !tok.HasSubtype("Elf") || tok.ManaCost != "" {
			t.Errorf("the token is %+v", tok)
		}
		s901RolledBase(t, g, tok)
	}
	if len(owners) != len(g.Seats) {
		t.Errorf("tokens went to %d players, want every player", len(owners))
	}
	if g.Monarch != me.ID {
		t.Errorf("the monarch is %v, want the planar controller", g.Monarch)
	}
}
