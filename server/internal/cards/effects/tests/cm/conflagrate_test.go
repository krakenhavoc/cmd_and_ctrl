package testscm

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// conflagrate_test.go — Conflagrate (#5596): X damage divided among any
// number of targets, X paid twice in mana from hand, or by discarding X
// cards when flashed back.

const conflagrateOracle = "0de0bc10-9699-47f9-bb98-b5bac2063756"

func conflagrateCard(owner uuid.UUID) game.Card {
	return game.Card{InstanceID: uuid.New(), Name: "Conflagrate", TypeLine: "Sorcery", ManaCost: "{X}{X}{R}",
		OracleID: conflagrateOracle, Owner: owner, Controller: owner}
}

func conflagrateFiller(owner uuid.UUID, name string) game.Card {
	return game.Card{InstanceID: uuid.New(), Name: name, TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Owner: owner, Controller: owner}
}

func TestConflagrateIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(conflagrateOracle)
	if !ok {
		t.Fatal("Conflagrate is not in the catalog")
	}
	if spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("completeness %v with %d caveats, want Full with none", spec.Completeness, len(spec.Caveats))
	}
	if len(spec.AlternativeCosts) != 1 || !spec.AlternativeCosts[0].CardCountFromX() {
		t.Errorf("flashback is not a discard-X cost: %+v", spec.AlternativeCosts)
	}
}

// From hand, X = 2 costs {2}{2}{R} — five mana — and divides 2 damage.
func TestConflagrateFromHandPaysXTwiceAndDivides(t *testing.T) {
	g, me, opp := effectstest.P7Table(t)
	a := effectstest.B12Creature(g, opp.ID, "A", "Creature — Wall", 0, 30)
	c := conflagrateCard(me.ID)
	g.WithWriteLock(func() {
		me.Hand.PushTop(c)
		effectstest.FillPoolColored(me, "R", 1)
		effectstest.FillPool(me, 3)
	})
	params := game.CastSpellParams{Strict: true, XValue: 2,
		Targets:      []game.TargetRef{{Kind: game.TargetCard, ID: a}, {Kind: game.TargetPlayer, ID: opp.ID}},
		Distribution: map[uuid.UUID]int{a: 1, opp.ID: 1}}
	if err := g.CastSpell(me.ID, c.InstanceID, params); err == nil {
		t.Fatal("X = 2 was cast for four mana: the cost is {X}{X}{R}")
	}
	g.WithWriteLock(func() { effectstest.FillPool(me, 1) })
	life := opp.Life
	if err := g.CastSpell(me.ID, c.InstanceID, params); err != nil {
		t.Fatalf("cast X = 2 for five mana: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if d := effectstest.E2Card(t, g, a).DamageMarked; d != 1 {
		t.Errorf("the wall has %d damage, want 1", d)
	}
	if opp.Life != life-1 {
		t.Errorf("opponent at %d life, want %d", opp.Life, life-1)
	}
	if !me.Graveyard.Contains(c.InstanceID) {
		t.Error("Conflagrate cast from hand is not in the graveyard")
	}
}

// Flashback—{R}{R}, discard X cards: X = 2 discards exactly the two named
// cards, the spell divides 2, and it is exiled as it leaves the stack.
func TestConflagrateFlashbackDiscardsXCardsAndReadsX(t *testing.T) {
	g, me, opp := effectstest.P7Table(t)
	a := effectstest.B12Creature(g, opp.ID, "A", "Creature — Wall", 0, 30)
	b := effectstest.B12Creature(g, opp.ID, "B", "Creature — Wall", 0, 30)
	c := conflagrateCard(me.ID)
	f1, f2, keep := conflagrateFiller(me.ID, "Fuel A"), conflagrateFiller(me.ID, "Fuel B"), conflagrateFiller(me.ID, "Kept")
	g.WithWriteLock(func() {
		me.Hand.Cards = nil
		me.Hand.PushTop(f1)
		me.Hand.PushTop(f2)
		me.Hand.PushTop(keep)
		me.Graveyard.PushTop(c)
		effectstest.FillPoolColored(me, "R", 2)
	})
	if err := g.CastSpell(me.ID, c.InstanceID, game.CastSpellParams{Strict: true, FromZone: "graveyard",
		AlternativeCost: "flashback", XValue: 2, AltCostIDs: []uuid.UUID{f1.InstanceID, f2.InstanceID},
		Targets:      []game.TargetRef{{Kind: game.TargetCard, ID: a}, {Kind: game.TargetCard, ID: b}},
		Distribution: map[uuid.UUID]int{a: 1, b: 1}}); err != nil {
		t.Fatalf("flashback X = 2: %v", err)
	}
	if !me.Graveyard.Contains(f1.InstanceID) || !me.Graveyard.Contains(f2.InstanceID) {
		t.Error("the two named cards were not discarded as the cost was paid")
	}
	if !me.Hand.Contains(keep.InstanceID) {
		t.Error("a card that was not named left the hand")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if d := effectstest.E2Card(t, g, a).DamageMarked; d != 1 {
		t.Errorf("a: %d damage, want 1", d)
	}
	if d := effectstest.E2Card(t, g, b).DamageMarked; d != 1 {
		t.Errorf("b: %d damage, want 1", d)
	}
	if !g.Exile.Contains(c.InstanceID) || me.Graveyard.Contains(c.InstanceID) {
		t.Error("the flashed-back Conflagrate was not exiled")
	}
}

// The discard is exactly X: one card named for X = 2 is refused, as are a
// card not in the hand and {R}{R} short.
func TestConflagrateFlashbackRefusesAWrongDiscard(t *testing.T) {
	g, me, opp := effectstest.P7Table(t)
	a := effectstest.B12Creature(g, opp.ID, "A", "Creature — Wall", 0, 30)
	c := conflagrateCard(me.ID)
	f1, f2 := conflagrateFiller(me.ID, "Fuel A"), conflagrateFiller(me.ID, "Fuel B")
	gy := conflagrateFiller(me.ID, "In the graveyard")
	g.WithWriteLock(func() {
		me.Hand.Cards = nil
		me.Hand.PushTop(f1)
		me.Hand.PushTop(f2)
		me.Graveyard.PushTop(gy)
		me.Graveyard.PushTop(c)
		effectstest.FillPoolColored(me, "R", 2)
	})
	cast := func(x int, ids ...uuid.UUID) error {
		return g.CastSpell(me.ID, c.InstanceID, game.CastSpellParams{Strict: true, FromZone: "graveyard",
			AlternativeCost: "flashback", XValue: x, AltCostIDs: ids,
			Targets:      []game.TargetRef{{Kind: game.TargetCard, ID: a}},
			Distribution: map[uuid.UUID]int{a: x}})
	}
	if err := cast(2, f1.InstanceID); err == nil {
		t.Error("X = 2 with one card named was accepted")
	}
	if err := cast(2, f1.InstanceID, gy.InstanceID); err == nil {
		t.Error("a graveyard card paid the discard")
	}
	g.WithWriteLock(func() { me.ManaPool.EmptyPool(); effectstest.FillPoolColored(me, "R", 1) })
	if err := cast(2, f1.InstanceID, f2.InstanceID); err == nil {
		t.Error("the flashback was cast with {R} for {R}{R}")
	}
	if !me.Hand.Contains(f1.InstanceID) || !me.Hand.Contains(f2.InstanceID) {
		t.Error("a refused cast discarded a card")
	}
}
