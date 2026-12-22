package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_tap11_held_budget_test.go — #7144. The held cards' judge
// capped its planner runs over its whole life, not per plan judged. On
// a board of many held cards and many lands in hand, the first plan
// judged spent the cap, and every alternative after it read no held
// card payable, so a plan that taps a Signet in a land's place, leaving
// more held cards payable, could never score better.

const testTap11CityOfBrass = "test-tap11-city-of-brass"

// tap11FarewellTable is seed 135101 r8 (the Y'shtola deck): seven lands
// and a Dimir Signet untapped, a land drop left, eight lands and twelve
// held cards in hand.
func tap11FarewellTable(t *testing.T, held bool) (*Game, *Player, map[string]uuid.UUID) {
	t.Helper()
	g, me, _ := costedTable(t)
	rider := func(*Game, uuid.UUID, uuid.UUID) error { return nil }
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testTap11CityOfBrass:
			return []ManaAbilityShape{{TapCost: true, Produced: "{W|U|B|R|G}", Label: "Add one mana of any color. 1 damage to you", Rider: rider, RiderSelfDamage: 1}}
		case "zz11-dimir":
			return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{U}{B}", Label: "{1}, {T}: Add {U}{B}"}}
		}
		return nil
	})
	me.Life = 40
	ids := map[string]uuid.UUID{
		"bog":     pushPlannerSource(g, me, "Bojuka Bog", "Land", "", tapAbility("{B}")),
		"city":    pushBattlefieldForTest(g, me.ID, "City of Brass", "Land", testTap11CityOfBrass),
		"tundra":  pushLandFor(g, me, "Tundra", "Land — Plains Island"),
		"shrine":  pushLandFor(g, me, "Godless Shrine", "Land — Plains Swamp"),
		"tower":   pushPlannerSource(g, me, "Command Tower", "Land", "", tapAbility("{W|U|B}")),
		"sanctum": pushPlannerSource(g, me, "Shattered Sanctum", "Land", "", tapAbility("{W|B}")),
		"signet":  pushBattlefieldForTest(g, me.ID, "Dimir Signet", "Artifact", "zz11-dimir"),
		"grave":   pushLandFor(g, me, "Watery Grave", "Land — Island Swamp"),
	}
	for _, l := range [][2]string{
		{"Polluted Delta", "Land"}, {"Drowned Catacomb", "Land — Island Swamp"},
		{"Hallowed Fountain", "Land — Plains Island"}, {"Plains", "Basic Land — Plains"},
		{"Deserted Beach", "Land — Plains Island"}, {"Swamp", "Basic Land — Swamp"},
		{"Glacial Fortress", "Land — Plains Island"}, {"Island", "Basic Land — Island"},
	} {
		c := NewCard(l[0], me.ID)
		c.TypeLine = l[1]
		me.Hand.PushTop(c)
	}
	if held {
		for _, s := range [][2]string{
			{"Dig Through Time", "{6}{U}{U}"}, {"Generous Gift", "{2}{W}"}, {"Divination", "{2}{U}"},
			{"Wrath of God", "{2}{W}{W}"}, {"Ambition's Cost", "{3}{B}"}, {"Treasure Cruise", "{7}{U}"},
			{"Teferi, Master of Time", "{2}{U}{U}"}, {"Orzhov Signet", "{2}"}, {"Counterspell", "{U}{U}"},
			{"Cyclonic Rift", "{1}{U}"}, {"Aetherize", "{3}{U}"}, {"Void Rend", "{W}{U}{B}"},
		} {
			pushHandSpell(me, s[0], "Instant", s[1])
		}
	}
	return g, me, ids
}

// TestAutoTapTapsASignetInALandsPlaceForHeldCards is the Farewell board:
// with the Signet funded in a land's place, two lands of any colour stay
// (Command Tower and City of Brass, or Bojuka Bog and City of Brass), and
// with the land drop they pay Counterspell, Cyclonic Rift and more. The
// lands alone leave City of Brass and the Signet, which make only {U}{B}.
func TestAutoTapTapsASignetInALandsPlaceForHeldCards(t *testing.T) {
	g, me, ids := tap11FarewellTable(t, true)
	if err := castAutoTapped(g, me, "{4}{W}{W}"); err != nil {
		t.Fatalf("auto-tapped {4}{W}{W}: %v", err)
	}
	if !isTapped(t, g, ids["signet"]) {
		t.Error("the Dimir Signet stayed untapped; funded in a land's place it leaves more held cards payable")
	}
	if me.Life != 40 {
		t.Errorf("life = %d, want 40", me.Life)
	}
	if n := me.ManaPool.Total(); n != 0 {
		t.Errorf("%d mana floating, want none: %v", n, me.ManaPool)
	}
}

// Guard: with nothing held at stake, the lands pay and the Signet stays
// (no extra activation for nothing).
func TestAutoTapLeavesTheSignetWhenNothingHeldIsAtStake(t *testing.T) {
	g, me, ids := tap11FarewellTable(t, false)
	if err := castAutoTapped(g, me, "{4}{W}{W}"); err != nil {
		t.Fatalf("auto-tapped {4}{W}{W}: %v", err)
	}
	if isTapped(t, g, ids["signet"]) {
		t.Error("the Dimir Signet was tapped with nothing held at stake")
	}
	if me.Life != 40 {
		t.Errorf("life = %d, want 40", me.Life)
	}
}

// The judge gives every plan it weighs the same budget: a plan judged
// after a costly one reads as many held cards payable as it does alone.
func TestHeldJudgeBudgetIsPerPlan(t *testing.T) {
	g, me, ids := tap11FarewellTable(t, true)
	g.mu.Lock()
	defer g.mu.Unlock()
	wish := &autoTapWish{}
	costed := netPositiveCosted(gatherSources(g, me.ID, nil, wish, true))
	all := append(gatherWishedSources(g, me.ID, nil, wish), costed...)
	newJudge := func() *heldJudge {
		return &heldJudge{g: g, controller: me.ID, held: heldCardsFor(g, me.ID, uuid.Nil), lands: landDropColors(g, me.ID), base: map[uuid.UUID]bool{}}
	}
	// The lands' plan: everything but City of Brass and the Signet.
	var lands tapPlan
	for _, k := range []string{"bog", "tundra", "shrine", "tower", "sanctum", "grave"} {
		lands = append(lands, plannedTap{CardID: ids[k]})
	}
	// Leaves City of Brass and Command Tower.
	var signet tapPlan
	for _, k := range []string{"bog", "tundra", "shrine", "sanctum", "grave", "signet"} {
		signet = append(signet, plannedTap{CardID: ids[k]})
	}
	alone, _ := newJudge().judge(signet, all)
	j := newJudge()
	first, _ := j.judge(lands, all)
	second, _ := j.judge(signet, all)
	if second.payable != alone.payable {
		t.Errorf("judged second, the Signet plan leaves %d held cards payable; judged alone, %d", second.payable, alone.payable)
	}
	if alone.payable <= first.payable {
		t.Errorf("the Signet plan leaves %d held cards payable, the lands' plan %d; the board should tell them apart", alone.payable, first.payable)
	}
}
