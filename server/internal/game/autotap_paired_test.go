package game

import (
	"slices"
	"testing"

	"github.com/google/uuid"
)

// autotap_paired_test.go — #7326, option 1 (owner decision 2026-12-23): one
// auto-tapped payment may tap a Ramos artifact for mana and then sacrifice
// it for more.

func pushRamos(g *Game, p *Player, name, color string) uuid.UUID {
	return pushIntrinsicPermanent(g, p, name, "Artifact", ramosShape(color), nil)
}

// pairedPlan is the plan for `cost`, which must have `n` entries.
func pairedPlan(t *testing.T, g *Game, p *Player, cost string, n int) tapPlan {
	t.Helper()
	plan, _, ok := g.autoTapTopUpLocked(p.ID, costFor(t, cost), 0, ManaSpendContext{}, nil, 0)
	if !ok || len(plan) != n {
		t.Fatalf("plan for %s = %+v, %v; want %d entries", cost, plan, ok, n)
	}
	return plan
}

func TestAutoTapTapsThenSacrificesOneRamosArtifact(t *testing.T) {
	g, me := restrictedBoard(t)
	skull := pushRamos(g, me, "Skull of Ramos", "{B}")
	if !topUpPays(g, me.ID, costFor(t, "{B}{B}")) {
		t.Fatal("probe: an untapped Skull of Ramos is {B}{B}")
	}
	plan := pairedPlan(t, g, me, "{B}{B}", 2)
	first := g.plannedAbilityLocked(me.ID, g.Battlefield.Cards[0], plan[0], &ManaSpendContext{})
	if plan[0].CardID != skull || plan[1].CardID != skull || first == nil || !first.TapCost {
		t.Fatalf("plan = %+v; want the Skull's tap, then its sacrifice", plan)
	}
	if err := castAutoTapped(g, me, "{B}{B}"); err != nil {
		t.Fatalf("cast: %v", err)
	}
	if onBattlefieldForTest(g, skull) || !me.Graveyard.Contains(skull) || me.ManaPool.Total() != 0 {
		t.Errorf("Skull should be in the graveyard and the pool empty: %v", me.ManaPool)
	}
	tap, sac := -1, -1
	for i, ev := range g.Events {
		if ev.CardID == skull && ev.Kind == EventTapCard {
			tap = i
		}
		if ev.CardID == skull && ev.Kind == EventManaAbilityActivated && !ev.TapSymbol {
			sac = i
		}
	}
	if tap < 0 || sac < tap {
		t.Errorf("tap event at %d, sacrifice activation at %d; want the tap first", tap, sac)
	}
}

// Undo restores a clone taken before the action (ws.Room.Undo), so the
// payment must not reach into one.
func TestATapThenSacrificePaymentLeavesTheUndoCopyAlone(t *testing.T) {
	g, me := restrictedBoard(t)
	skull := pushRamos(g, me, "Skull of Ramos", "{B}")
	spell := pushTypedCardToHandWithCost(me, "Spell", "Instant", "{B}{B}")
	before := g.cloneLocked()
	if err := g.CastSpell(me.ID, spell, CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatal(err)
	}
	was := before.playerByIDLocked(me.ID)
	if !onBattlefieldForTest(before, skull) || tappedForTest(before, skull) || was.ManaPool.Total() != 0 || !was.Hand.Contains(spell) {
		t.Error("the copy taken before the cast shares state with the payment")
	}
}

func TestAutoTapRefusesARamosPaymentWithNothingSpent(t *testing.T) {
	for _, cost := range []string{"{B}{B}{B}", "{B}{U}", "{3}"} {
		g, me := restrictedBoard(t)
		skull := pushRamos(g, me, "Skull of Ramos", "{B}")
		if topUpPays(g, me.ID, costFor(t, cost)) {
			t.Errorf("probe: %s is not payable", cost)
		}
		if err := castAutoTapped(g, me, cost); err == nil {
			t.Fatalf("%s was paid from one Skull of Ramos", cost)
		}
		if !onBattlefieldForTest(g, skull) || tappedForTest(g, skull) || me.ManaPool.Total() != 0 {
			t.Errorf("%s: refused, but the Skull was spent (pool %v)", cost, me.ManaPool)
		}
	}
}

// A tapped or locked artifact, or one the cast sacrifices, is not two mana.
func TestARamosArtifactIsTwoManaOnlyUntappedAndFree(t *testing.T) {
	g, me := restrictedBoard(t)
	skull := pushRamos(g, me, "Skull of Ramos", "{B}")
	can := func(cost string, ex map[uuid.UUID]bool) bool {
		return g.AutoTapTopUpForEffectExcluding(me.ID, costFor(t, cost), 0, ManaSpendContext{}, ex)
	}
	if can("{1}", map[uuid.UUID]bool{skull: true}) {
		t.Error("a locked Skull was planned")
	}
	if !can("{1}", map[uuid.UUID]bool{skull: false}) || can("{2}", map[uuid.UUID]bool{skull: false}) {
		t.Error("a Skull named to a sacrifice cost may tap, and no more")
	}
	g.Battlefield.Cards[0].Tapped = true
	if !can("{1}", nil) || can("{2}", nil) {
		t.Error("a tapped Skull is worth its sacrifice alone")
	}
	if err := castAutoTapped(g, me, "{B}"); err != nil || onBattlefieldForTest(g, skull) {
		t.Errorf("a tapped Skull pays {B} by its sacrifice: %v", err)
	}
}

// Nothing is sacrificed where a tap pays: another land's, the other Ramos
// artifact's, or a Signet's, and only as many go as the cost needs.
func TestAutoTapSacrificesARamosArtifactOnlyForManaNoTapMakes(t *testing.T) {
	for _, tc := range []struct {
		cost      string
		swamps    int
		signet    bool
		sacrifice int
	}{
		{"{2}", 0, false, 0},
		{"{2}{B}", 1, false, 0},
		{"{3}", 0, false, 1},
		{"{2}{B}{B}", 0, false, 2},
		{"{3}{B}", 1, false, 1},
		{"{3}", 0, true, 0},
		{"{4}", 0, true, 1},
	} {
		g, p, _ := costedTable(t)
		ramos := []uuid.UUID{pushRamos(g, p, "Skull of Ramos", "{B}"), pushRamos(g, p, "Skull of Ramos", "{B}")}
		for range tc.swamps {
			pushBattlefieldForTest(g, p.ID, "Swamp", "Basic Land — Swamp", "")
		}
		if tc.signet {
			pushBattlefieldForTest(g, p.ID, "Orzhov Signet", "Artifact", "zz-orzhov")
		}
		if err := castAutoTapped(g, p, tc.cost); err != nil {
			t.Errorf("%+v: %v", tc, err)
			continue
		}
		gone := 0
		for _, id := range ramos {
			if !onBattlefieldForTest(g, id) {
				gone++
			}
		}
		if gone != tc.sacrifice {
			t.Errorf("%+v: %d sacrificed, want %d", tc, gone, tc.sacrifice)
		}
	}
}

// The floating pool is spent first, and a Signet may be funded by either row.
func TestAutoTapPairsARamosArtifactWithThePoolAndASignet(t *testing.T) {
	g, p, ids := costedTable(t, "zz-orzhov")
	skull := pushRamos(g, p, "Skull of Ramos", "{B}")
	if err := castAutoTapped(g, p, "{W}{B}{B}"); err != nil {
		t.Fatalf("Skull twice and the Signet pay {W}{B}{B}: %v", err)
	}
	if onBattlefieldForTest(g, skull) || !tappedForTest(g, ids["zz-orzhov"][0]) || p.ManaPool.Total() != 0 {
		t.Errorf("want the Skull gone, the Signet tapped, nothing floating: %v", p.ManaPool)
	}

	g, me := restrictedBoard(t)
	skull = pushRamos(g, me, "Skull of Ramos", "{B}")
	me.ManaPool.AddMana(ManaToken{Color: "R", Source: uuid.New()})
	if err := castAutoTapped(g, me, "{R}{B}{B}"); err != nil || onBattlefieldForTest(g, skull) {
		t.Errorf("{R} floating and the Skull twice pay {R}{B}{B}: %v", err)
	}
}

// The preview and the bare ID list name the artifact once, with both costs.
func TestAutoTapPreviewListsAPairedArtifactOnce(t *testing.T) {
	g, me := restrictedBoard(t)
	skull := pushRamos(g, me, "Skull of Ramos", "{B}")
	rows, ok := g.AutoTapPlanToppingUp(me.ID, costFor(t, "{2}"), 0, ManaSpendContext{}, nil, 0)
	if !ok || len(rows) != 1 || rows[0].CardID != skull || !rows[0].Taps || !rows[0].Sacrifices {
		t.Errorf("preview = %+v, %v; want one tap-and-sacrifice row", rows, ok)
	}
	ids, ok := g.AutoTapForCost(me.ID, costFor(t, "{1}{B}"), 0)
	if !ok || !slices.Equal(ids, []uuid.UUID{skull}) {
		t.Errorf("AutoTapForCost = %v, %v; want the Skull once", ids, ok)
	}
	// X counts the second mana too.
	if ids, ok := g.AutoTapForCost(me.ID, costFor(t, "{X}{B}"), 1); !ok || len(ids) != 1 {
		t.Errorf("{X}{B} for 1 = %v, %v", ids, ok)
	}
}

// The held-cards judge and manaLeftAfter count what the payment can reach:
// two for an untapped Skull, one once a plan taps it, none after both.
func TestTheHeldJudgeCountsBothRowsOfARamosArtifact(t *testing.T) {
	g, me := restrictedBoard(t)
	skull := pushRamos(g, me, "Skull of Ramos", "{B}")
	sources := gatherWishedSources(g, me.ID, nil, nil)
	both := pairedPlan(t, g, me, "{B}{B}", 2)
	for _, tc := range []struct {
		name     string
		plan     tapPlan
		left     int
		one, two bool
	}{
		{"untapped", nil, 2, true, true},
		{"tapped", both[:1], 1, true, false},
		{"sacrificed", both[1:], 0, false, false},
		{"both", both, 0, false, false},
	} {
		if left := manaLeftAfter(tc.plan, sources, nil); left != tc.left {
			t.Errorf("%s: manaLeftAfter = %d, want %d", tc.name, left, tc.left)
		}
		for cost, want := range map[string]bool{"{B}": tc.one, "{B}{B}": tc.two} {
			j := &heldJudge{g: g, controller: me.ID, held: []heldCard{{cost: costFor(t, cost)}}, sources: NewManaSourceMemo(g)}
			if sc, _ := j.judge(tc.plan, sources); (sc.payable == 1) != want {
				t.Errorf("%s: a held %s payable = %v, want %v", tc.name, cost, sc.payable == 1, want)
			}
		}
	}
	if !onBattlefieldForTest(g, skull) {
		t.Error("judging spent the Skull")
	}
}

// Rows pair by shape. Two {T} rows, a {T} that itself sacrifices, a second
// row that owes mana and one whose gate the tap could change do not.
func TestOnlyATapAndATaplessSacrificePair(t *testing.T) {
	tap := ManaAbilityShape{TapCost: true, Produced: "{B}", Label: "tap"}
	sac := ManaAbilityShape{SacrificeCost: true, Produced: "{G}{G}", Label: "sac"}
	with := func(a ManaAbilityShape, f func(*ManaAbilityShape)) ManaAbilityShape { f(&a); return a }
	for _, tc := range []struct {
		name string
		rows []ManaAbilityShape
		cost string
		want bool
	}{
		{"tap and sacrifice", []ManaAbilityShape{tap, sac}, "{B}{G}{G}", true},
		{"listed the other way", []ManaAbilityShape{sac, tap}, "{B}{G}{G}", true},
		{"two taps", []ManaAbilityShape{tap, with(tap, func(a *ManaAbilityShape) { a.Label = "tap 2" })}, "{B}{B}", false},
		{"two sacrifices", []ManaAbilityShape{sac, with(sac, func(a *ManaAbilityShape) { a.Label = "sac 2" })}, "{G}{G}{G}", false},
		{"a tap that sacrifices", []ManaAbilityShape{with(tap, func(a *ManaAbilityShape) { a.SacrificeCost = true }), sac}, "{B}{G}{G}", false},
		{"a sacrifice that taps", []ManaAbilityShape{tap, with(sac, func(a *ManaAbilityShape) { a.TapCost = true })}, "{B}{G}{G}", false},
		{"a tap that owes mana", []ManaAbilityShape{with(tap, func(a *ManaAbilityShape) { a.ManaCost = "{1}"; a.Produced = "{B}{B}" }), sac}, "{B}{B}{G}", false},
		{"a gated sacrifice", []ManaAbilityShape{tap, with(sac, func(a *ManaAbilityShape) {
			a.Condition = func(g *Game, _, id uuid.UUID) bool {
				c, ok := g.battlefieldCardLocked(id)
				return ok && !c.Tapped
			}
		})}, "{B}{G}{G}", false},
	} {
		g, me := restrictedBoard(t)
		id := pushIntrinsicPermanent(g, me, "Rock", "Artifact", tc.rows, nil)
		if got := topUpPays(g, me.ID, costFor(t, tc.cost)); got != tc.want {
			t.Errorf("%s: probe %s = %v, want %v", tc.name, tc.cost, got, tc.want)
		}
		if err := castAutoTapped(g, me, tc.cost); (err == nil) != tc.want {
			t.Errorf("%s: cast %s: %v, want paid = %v", tc.name, tc.cost, err, tc.want)
		} else if !tc.want && (tappedForTest(g, id) || !onBattlefieldForTest(g, id)) {
			t.Errorf("%s: refused, but the rock was spent", tc.name)
		}
	}
}

// #7326, seed 86603 r7 (Nicol Bolas's seat). The issue gives the spell,
// Invert // Invent's {U/R} half, Heart of Ramos, a Mountain and the held
// Nicol Bolas; the other lands are the fewest that make its text true.
// After the payment Nicol Bolas is still castable, by the auto-tapper.
func TestAutoTapKeepsNicolBolasCastableAfterInvert(t *testing.T) {
	g, me := restrictedBoard(t)
	mountain := pushBattlefieldForTest(g, me.ID, "Mountain", "Basic Land — Mountain", "")
	for range 3 {
		pushBattlefieldForTest(g, me.ID, "Island", "Basic Land — Island", "")
		pushBattlefieldForTest(g, me.ID, "Swamp", "Basic Land — Swamp", "")
	}
	heart := pushRamos(g, me, "Heart of Ramos", "{R}")
	bolas := pushHandSpell(me, "Nicol Bolas", "Instant", "{2}{U}{U}{B}{B}{R}{R}")
	autoCast(t, g, me, "Invert", "Instant", "{U/R}", "")
	if !onBattlefieldForTest(g, heart) {
		t.Error("Heart of Ramos was sacrificed for a mana a tap makes")
	}
	if !tappedForTest(g, heart) || tappedForTest(g, mountain) {
		t.Error("the Heart's {T} should pay, and the Mountain stay untapped")
	}
	if err := g.CastSpell(me.ID, bolas, CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Errorf("Nicol Bolas after Invert: %v", err)
	}
}

func BenchmarkPairedPayment(b *testing.B) {
	for _, bc := range []struct {
		name  string
		ramos int
		cost  string
	}{{"no pair refused", 0, "{B}{B}{B}{G}"}, {"pair refused", 4, "{B}{B}{B}{G}"}, {"pair paid", 4, "{20}{B}{B}{B}{B}{B}"}} {
		b.Run(bc.name, func(b *testing.B) {
			g := newActiveGameWithSeats(b, 2)
			me := g.Seats[0]
			for range 20 - bc.ramos {
				pushBattlefieldForTest(g, me.ID, "Swamp", "Basic Land — Swamp", "")
			}
			for range bc.ramos {
				pushRamos(g, me, "Skull of Ramos", "{B}")
			}
			cost, err := ParseCost(bc.cost)
			if err != nil {
				b.Fatal(err)
			}
			for b.Loop() {
				topUpPays(g, me.ID, cost)
			}
		})
	}
}
