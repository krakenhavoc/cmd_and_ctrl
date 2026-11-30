package game

import (
	"encoding/json"
	"slices"
	"testing"
)

// mana_trigger_optional_test.go — #5458, ADR 0074 amendment 2026-11-30: a
// triggered mana ability whose mana is a "may" and carries a spend
// restriction (Snowfall: "Whenever an Island is tapped for mana, its
// controller may add an additional {U}. ... Spend this mana only to pay
// cumulative upkeep costs."). CR 605.4a: it still uses no stack; CR 106.6:
// the restriction rides the mana.

const snowfallTestOracle = "test-snowfall"

func snowfallTrigger() ManaTrigger {
	return ManaTrigger{
		Label:        "Snowfall — add an additional {U}?",
		AppliesTo:    func(prod ManaProduced, _ *Card, _ *Game) bool { return prod.Source.HasSubtype("Island") },
		Produced:     func(ManaProduced, *Card, *Game) string { return "{U}" },
		Optional:     true,
		Restrictions: []string{ManaRestrictCumulativeUpkeep},
	}
}

func snowfallTable(t *testing.T) (*Game, *Player, *Player) {
	t.Helper()
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	pushBattlefieldForTest(g, opp.ID, "Snowfall", "Enchantment", snowfallTestOracle)
	withCatalogManaTriggers(t, func(key string) []ManaTrigger {
		if key == snowfallTestOracle {
			return []ManaTrigger{snowfallTrigger()}
		}
		return nil
	})
	return g, me, opp
}

func snowfallConfirm(g *Game) *PendingChoice {
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == PendingChoiceConfirm {
			return c
		}
	}
	return nil
}

// TestOptionalManaTriggerAsksAndAddsRestrictedMana is the positive case: a
// manual tap of an Island (anyone's Snowfall) asks the Island's controller,
// and a yes adds {U} restricted to cumulative upkeep costs.
func TestOptionalManaTriggerAsksAndAddsRestrictedMana(t *testing.T) {
	g, me, _ := snowfallTable(t)
	island := pushBattlefieldForTest(g, me.ID, "Island", "Basic Land — Island", "test-island")
	if err := g.ActivateManaAbility(me.ID, island, 0, ManaAbilityParams{}); err != nil {
		t.Fatalf("ActivateManaAbility: %v", err)
	}
	if got := poolColors(me); got["U"] != 1 {
		t.Fatalf("pool %v before the answer: want only the Island's {U}", got)
	}
	c := snowfallConfirm(g)
	if c == nil || c.Chooser != me.ID {
		t.Fatalf("confirm %+v: want the Island's controller asked", c)
	}
	if len(g.PendingTriggers) != 0 || len(g.Stack.Cards) != 0 {
		t.Error("the mana trigger used the stack (CR 605.4a)")
	}
	if err := g.ResolveConfirm(c.ID, me.ID, true); err != nil {
		t.Fatalf("ResolveConfirm: %v", err)
	}
	restricted := 0
	for _, tok := range me.ManaPool {
		if tok.Color == "U" && slices.Contains(tok.Restrictions, ManaRestrictCumulativeUpkeep) {
			restricted += max(tok.Count, 1)
		}
	}
	if restricted != 1 || poolColors(me)["U"] != 2 {
		t.Errorf("pool %v, restricted {U} %d: want the Island's {U} and one restricted {U}", poolColors(me), restricted)
	}
}

// TestOptionalManaTriggerDeclineAddsNothing is the refusal of the "may".
func TestOptionalManaTriggerDeclineAddsNothing(t *testing.T) {
	g, me, _ := snowfallTable(t)
	island := pushBattlefieldForTest(g, me.ID, "Island", "Basic Land — Island", "test-island")
	if err := g.ActivateManaAbility(me.ID, island, 0, ManaAbilityParams{}); err != nil {
		t.Fatalf("ActivateManaAbility: %v", err)
	}
	if err := g.ResolveConfirm(snowfallConfirm(g).ID, me.ID, false); err != nil {
		t.Fatalf("ResolveConfirm: %v", err)
	}
	if got := poolColors(me); got["U"] != 1 {
		t.Errorf("pool %v: a declined may added mana", got)
	}
}

// TestOptionalManaTriggerIsNotPlannedAndAutoTapDeclines: the planner never
// counts the "may" mana, and the auto-tap executor neither adds it nor asks.
func TestOptionalManaTriggerIsNotPlannedAndAutoTapDeclines(t *testing.T) {
	g, me, _ := snowfallTable(t)
	island := pushBattlefieldForTest(g, me.ID, "Island", "Basic Land — Island", "test-island")
	card, _ := battlefieldCardByID(g, island)
	prod := ManaProduced{Source: card, Controller: me.ID, Colors: []string{"U"}}
	var tm triggerMana
	g.WithWriteLock(func() { tm = g.triggerManaLocked(prod, false) })
	if len(tm.slots) != 0 {
		t.Errorf("the planner counted %d slots of a may", len(tm.slots))
	}
	var pending []ColorRequirement
	g.WithWriteLock(func() { g.fireManaTriggersLocked(prod, &pending, nil) })
	if snowfallConfirm(g) != nil || poolColors(me)["U"] != 0 {
		t.Error("the auto-tap executor asked or added the may")
	}
}

// TestOptionalManaTriggerConfirmSurvivesASnapshotRoundTrip: the open
// question is keyed data, and the restored table adds the same restricted
// mana on a yes.
func TestOptionalManaTriggerConfirmSurvivesASnapshotRoundTrip(t *testing.T) {
	g, me, _ := snowfallTable(t)
	island := pushBattlefieldForTest(g, me.ID, "Island", "Basic Land — Island", "test-island")
	if err := g.ActivateManaAbility(me.ID, island, 0, ManaAbilityParams{}); err != nil {
		t.Fatalf("ActivateManaAbility: %v", err)
	}
	c := snowfallConfirm(g)
	raw, err := json.Marshal(g.CaptureSnapshot())
	if err != nil {
		t.Fatal(err)
	}
	var back GameSnapshot
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatal(err)
	}
	r, err := back.RestoreStrict()
	if err != nil {
		t.Fatalf("restore: %v", err)
	}
	if err := r.ResolveConfirm(c.ID, me.ID, true); err != nil {
		t.Fatalf("ResolveConfirm after restore: %v", err)
	}
	rme := r.Seats[0]
	found := false
	for _, tok := range rme.ManaPool {
		if slices.Contains(tok.Restrictions, ManaRestrictCumulativeUpkeep) {
			found = true
		}
	}
	if !found {
		t.Error("the restored answer did not add the restricted mana")
	}
}
