package testsr

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// ring_out_test.go — Ring Out (S82 GAP10 seam S10-16, #6479): a library
// trigger whose free cast has its target fixed by the effect.

const ringOutOracle = "b23dc03a-6493-4f9f-b96a-60eeb12902f7"

const ringOutSolRing = "6ad8011d-3471-4369-9d68-b264cc027487"

func TestRingOutIsRegisteredFull(t *testing.T) {
	effectstest.StdRegisteredFull(t, ringOutOracle, "Ring Out")
}

// ringOutTable has the active seat cast a catalog Sol Ring while the next
// seat has Ring Out in their library (and an instant on the stack under
// it, a second noncreature spell Ring Out could otherwise target).
func ringOutTable(t *testing.T, solRingCaster func(g *game.Game, active, owner *game.Player) *game.Player) (g *game.Game, owner *game.Player, ringOut, solRing, other uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	active, opp, _ := effectstest.BlbB1Seats(g)
	owner = opp
	effectstest.ToMainForCost(t, g)
	// The active seat may cast spells as though they had flash, so Sol Ring
	// can go on the stack above a second noncreature spell.
	g.WithWriteLock(func() {
		g.GrantCastTimingForEffect(active.ID, game.CastTimingRule{Timing: game.TimingFlash}, "test flash", uuid.Nil, game.Duration{})
	})
	other = effectstest.CastCatalogSpell(t, g, "Other Spell", "Sorcery", "", nil)
	ringOut = effectstest.PushLibraryCardForTest(owner, game.Card{Name: "Ring Out", TypeLine: "Instant", ManaCost: "{1}{U}", OracleID: ringOutOracle})
	effectstest.PushLibraryCardForTest(owner, game.Card{Name: "Filler", TypeLine: "Instant"})
	caster := solRingCaster(g, active, owner)
	solRing = effectstest.CastFromSeat(t, g, caster, "Sol Ring", "Artifact", ringOutSolRing, nil)
	return g, owner, ringOut, solRing, other
}

func activeCasts(_ *game.Game, active, _ *game.Player) *game.Player { return active }

// ringOutToTheOffer resolves the trigger and finds Ring Out, answering
// the search.
func ringOutToTheOffer(t *testing.T, g *game.Game, owner *game.Player) *game.PendingChoice {
	t.Helper()
	for i := 0; i < 8 && effectstest.SearchChoiceFor(g, owner.ID) == nil; i++ {
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	effectstest.AnswerSearchNamed(t, g, owner.ID, "Ring Out")
	offer := effectstest.LatestChoiceOfKind(g, game.PendingChoiceResolutionCast)
	if offer == nil || offer.Chooser != owner.ID {
		t.Fatalf("Ring Out's owner was not offered its cast (offer %+v)", offer)
	}
	return offer
}

func TestRingOutCountersTheOpponentsSolRingFromTheLibrary(t *testing.T) {
	g, owner, ringOut, solRing, _ := ringOutTable(t, activeCasts)
	offer := ringOutToTheOffer(t, g, owner)
	libBefore := owner.Library.Size()
	// "Cast it": the empty answer is refused while the cast is legal.
	if err := g.ResolvePendingChoice(offer.ID, owner.ID, nil); err == nil {
		t.Fatal("declining the cast was accepted while it could be made")
	}
	// No targets announced: the permission gives it that Sol Ring.
	if err := g.CastForResolutionChoice(owner.ID, offer.ID, ringOut, game.CastSpellParams{FromZone: string(game.ZoneLibrary), Strict: true}); err != nil {
		t.Fatalf("casting Ring Out: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(solRing) || g.Stack.Contains(solRing) {
		t.Fatal("Sol Ring was not countered")
	}
	if !owner.Graveyard.Contains(ringOut) {
		t.Error("Ring Out did not resolve into its owner's graveyard")
	}
	if owner.Library.Size() != libBefore-1 || owner.Library.Contains(ringOut) {
		t.Errorf("library holds %d cards (was %d), want Ring Out gone and the rest kept", owner.Library.Size(), libBefore)
	}
}

func TestRingOutsCastIsHeldToThatSolRing(t *testing.T) {
	g, owner, ringOut, solRing, other := ringOutTable(t, activeCasts)
	offer := ringOutToTheOffer(t, g, owner)
	err := g.CastForResolutionChoice(owner.ID, offer.ID, ringOut, game.CastSpellParams{
		FromZone: string(game.ZoneLibrary), Strict: true,
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: other}},
	})
	if !errors.Is(err, game.ErrIllegalTarget) {
		t.Fatalf("a cast targeting another spell: err %v, want an illegal target", err)
	}
	// The legal targets of the cast are that Sol Ring only.
	var lt game.LegalTargets
	g.ReadSnapshot(func() {
		for _, c := range owner.Library.Cards {
			if c.InstanceID == ringOut {
				spec, _ := effects.Lookup(ringOutOracle)
				lt = g.LegalTargetsForEffect(game.SourceCast(owner.ID, &c), spec.Targets)
			}
		}
	})
	if len(lt.Cards) != 1 || lt.Cards[0] != solRing || len(lt.Players) != 0 {
		t.Errorf("legal targets %+v, want that Sol Ring alone", lt)
	}
	if err := g.CastForResolutionChoice(owner.ID, offer.ID, ringOut, game.CastSpellParams{
		FromZone: string(game.ZoneLibrary), Strict: true,
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: solRing}},
	}); err != nil {
		t.Fatalf("a cast naming that Sol Ring: %v", err)
	}
}

func TestRingOutIgnoresItsOwnersSolRingAndOtherSpells(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	active, _, _ := effectstest.BlbB1Seats(g)
	effectstest.ToMainForCost(t, g)
	effectstest.PushLibraryCardForTest(active, game.Card{Name: "Ring Out", TypeLine: "Instant", ManaCost: "{1}{U}", OracleID: ringOutOracle})
	effectstest.CastFromSeat(t, g, active, "Sol Ring", "Artifact", ringOutSolRing, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.SearchChoiceFor(g, active.ID); c != nil {
		t.Fatal("Ring Out triggered on its owner's own Sol Ring")
	}
}

func TestRingOutInHandDoesNotTrigger(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	active, opp, _ := effectstest.BlbB1Seats(g)
	effectstest.ToMainForCost(t, g)
	opp.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "Ring Out", TypeLine: "Instant", ManaCost: "{1}{U}", OracleID: ringOutOracle, Owner: opp.ID, Controller: opp.ID})
	effectstest.CastFromSeat(t, g, active, "Sol Ring", "Artifact", ringOutSolRing, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.SearchChoiceFor(g, opp.ID); c != nil {
		t.Fatal("Ring Out triggered from its owner's hand")
	}
}

func TestRingOutWithSolRingGoneOnlyShuffles(t *testing.T) {
	g, owner, ringOut, solRing, _ := ringOutTable(t, activeCasts)
	for i := 0; i < 8 && effectstest.SearchChoiceFor(g, owner.ID) == nil; i++ {
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	// Sol Ring leaves the stack before the search is answered.
	g.WithWriteLock(func() { _ = g.CounterTargetForEffect(solRing) })
	effectstest.AnswerSearchNamed(t, g, owner.ID, "Ring Out")
	if offer := effectstest.LatestChoiceOfKind(g, game.PendingChoiceResolutionCast); offer != nil {
		if err := g.CastForResolutionChoice(owner.ID, offer.ID, ringOut, game.CastSpellParams{FromZone: string(game.ZoneLibrary), Strict: true}); err == nil {
			t.Fatal("Ring Out was cast with that Sol Ring gone")
		}
		if err := g.ResolvePendingChoice(offer.ID, owner.ID, nil); err != nil {
			t.Fatalf("declining with no legal cast: %v", err)
		}
	}
	if !owner.Library.Contains(ringOut) {
		t.Error("Ring Out left the library without being cast")
	}
}
