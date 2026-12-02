package testsg

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// hanabi_blast_test.go — Hanabi Blast (#5603): 2 damage to any target, then
// the card returns to its owner's hand and its controller discards a card
// at random, with the returned card among the candidates.

const hanabiBlastOracle = "8e47b355-98fe-452a-a81e-b901c1f2cb6f"

func hanabiSeats(g *game.Game) (me, opp *game.Player) {
	seat := g.Turn.ActiveSeat
	return g.Seats[seat], g.Seats[(seat+1)%len(g.Seats)]
}

// hanabiCast puts Hanabi Blast in the active player's otherwise empty hand
// (plus `extra` filler cards), casts it at `target` and resolves it.
func hanabiCast(t *testing.T, g *game.Game, target game.TargetRef, extra int) (blast uuid.UUID, others []uuid.UUID) {
	t.Helper()
	me, _ := hanabiSeats(g)
	effectstest.AdvanceToMain(t, g)
	me.Hand.Cards = nil
	for i := 0; i < extra; i++ {
		id := uuid.New()
		me.Hand.PushTop(game.Card{InstanceID: id, Name: "Hand Filler", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
		others = append(others, id)
	}
	blast = uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: blast, Name: "Hanabi Blast", TypeLine: "Instant", ManaCost: "{1}{R}{R}",
		OracleID: hanabiBlastOracle, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, blast, game.CastSpellParams{Targets: []game.TargetRef{target}}); err != nil {
		t.Fatalf("CastSpell Hanabi Blast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	return blast, others
}

func TestHanabiBlastIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(hanabiBlastOracle)
	if !ok {
		t.Fatal("Hanabi Blast is not in the catalog")
	}
	if spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("completeness %v with %d caveats, want Full with none", spec.Completeness, len(spec.Caveats))
	}
}

// With nothing else in hand, the card that returned is the only card the
// random discard can take: Hanabi Blast ends in the graveyard.
func TestHanabiBlastDiscardsItselfFromAnOtherwiseEmptyHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := hanabiSeats(g)
	life := opp.Life
	blast, _ := hanabiCast(t, g, game.TargetRef{Kind: game.TargetPlayer, ID: opp.ID}, 0)
	if opp.Life != life-2 {
		t.Errorf("opponent at %d life, want %d", opp.Life, life-2)
	}
	if !me.Graveyard.Contains(blast) {
		t.Errorf("Hanabi Blast is not in the graveyard: it was the only card the discard could take")
	}
	if me.Hand.Size() != 0 {
		t.Errorf("hand holds %d cards, want 0", me.Hand.Size())
	}
}

// With one other card in hand, the returned card and that card are both
// candidates: exactly one of the two is discarded, the other stays.
func TestHanabiBlastReturnsThenDiscardsOneOfTwo(t *testing.T) {
	sawBlastKept, sawBlastDiscarded := false, false
	for seed := 0; seed < 24 && !(sawBlastKept && sawBlastDiscarded); seed++ {
		g := effectstest.NewCatalogGame(t)
		var key [32]byte
		key[0], key[1] = byte(seed), 0x5a
		g.SetRNGKeyForTest(key)
		me, opp := hanabiSeats(g)
		blast, others := hanabiCast(t, g, game.TargetRef{Kind: game.TargetPlayer, ID: opp.ID}, 1)
		if me.Hand.Size() != 1 || me.Graveyard.Size() < 1 {
			t.Fatalf("hand %d, graveyard %d: want one card kept and one discarded", me.Hand.Size(), me.Graveyard.Size())
		}
		switch {
		case me.Hand.Contains(blast) && me.Graveyard.Contains(others[0]):
			sawBlastKept = true
		case me.Hand.Contains(others[0]) && me.Graveyard.Contains(blast):
			sawBlastDiscarded = true
		default:
			t.Fatalf("neither Hanabi Blast nor the other card was discarded alone")
		}
	}
	if !sawBlastKept {
		t.Error("Hanabi Blast was never the card kept: did it reach the hand?")
	}
	if !sawBlastDiscarded {
		t.Error("Hanabi Blast was never the card discarded: was it in the hand when the discard was made?")
	}
}

// With its only target gone the spell does nothing (CR 608.2b): no return
// and no discard; it goes to the graveyard.
func TestHanabiBlastWithAnIllegalTargetDoesNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := hanabiSeats(g)
	bear := effectstest.Pr7bCreature(g, opp.ID, "Doomed Bear", 2, "{1}{G}", []string{"G"})
	effectstest.AdvanceToMain(t, g)
	me.Hand.Cards = nil
	filler := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: filler, Name: "Hand Filler", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
	blast := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: blast, Name: "Hanabi Blast", TypeLine: "Instant", ManaCost: "{1}{R}{R}",
		OracleID: hanabiBlastOracle, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, blast, game.CastSpellParams{Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}}}); err != nil {
		t.Fatalf("CastSpell Hanabi Blast: %v", err)
	}
	g.WithWriteLock(func() {
		if err := g.BounceToHandForEffect(bear); err != nil {
			t.Fatalf("bounce the target: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Graveyard.Contains(blast) {
		t.Error("the fizzled Hanabi Blast is not in the graveyard")
	}
	if !me.Hand.Contains(filler) {
		t.Error("the other card was discarded although the spell did nothing")
	}
}

// Flashed back (Snapcaster Mage), it is exiled instead of returned (CR
// 702.34a), and its controller still discards a card at random.
func TestHanabiBlastFlashedBackIsExiledAndStillDiscards(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := hanabiSeats(g)
	blast := effectstest.SeedGraveyardCard(t, g, "Hanabi Blast", "Instant", hanabiBlastOracle)
	effectstest.CastCatalogSpell(t, g, "Snapcaster Mage", "Creature — Human Wizard", effectstest.SnapcasterOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PickTriggerTarget(t, g, me.ID, blast)
	effectstest.PassPriorityAroundTable(t, g)
	me.Hand.Cards = nil
	filler := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: filler, Name: "Hand Filler", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
	life := opp.Life
	if err := g.CastSpell(me.ID, blast, game.CastSpellParams{
		FromZone: "graveyard", AlternativeCost: "flashback",
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}},
	}); err != nil {
		t.Fatalf("flash back Hanabi Blast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-2 {
		t.Errorf("opponent at %d life, want %d", opp.Life, life-2)
	}
	if !g.Exile.Contains(blast) {
		t.Error("the flashed-back Hanabi Blast is not in exile")
	}
	if me.Hand.Contains(blast) {
		t.Error("the flashed-back Hanabi Blast returned to the hand")
	}
	if !me.Graveyard.Contains(filler) {
		t.Error("the discard did not take the only card in hand")
	}
}
