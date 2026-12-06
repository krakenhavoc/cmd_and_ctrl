package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f203_test.go — GAP7 batch f203 (#6479). The cards that draw from the
// catalog use f205's small pool (a creature and an artifact at each mana value
// 1–4).

const (
	f203Vinesoul    = "565056b0-bd8f-459a-9c6c-22e2661f0ccb"
	f203Feaster     = "27eacfc1-d217-4e49-8007-902e5932b260"
	f203Lightshield = "5230d0fc-2688-495d-9fd0-0d71ac27c811"
	f203Ornate      = "352b5992-78ae-4e88-bd15-124ec8ed121a"
	f203Pool        = "f1304825-b424-4bb8-8d29-a9f1b1fa163b"
	f203FearChange  = "4b23689b-7375-4ef6-8ba1-1d384b569c8b"
	f203FearRidic   = "826ecbcf-ce78-46b0-9320-0db9f23ed7e8"
)

func TestF203CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f203Vinesoul: "Vinesoul Spider", f203Feaster: "Fuel Tank Feaster", f203Lightshield: "Lumbering Lightshield",
		f203Ornate: "Ornate Imitations", f203Pool: "Pool of Vigorous Growth", f203FearChange: "Fear of Change",
		f203FearRidic: "Fear of Ridicule",
	} {
		effectstest.StdRegisteredFull(t, oracle, name)
	}
}

// f203AdvanceToMyNext walks the turn cursor to the next time `step` comes round
// on `me`'s own turn.
func f203AdvanceToMyNext(t *testing.T, g *game.Game, me *game.Player, step game.Step) {
	t.Helper()
	for i := 0; i < 400; i++ {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
		if g.Turn.Step == step && g.Seats[g.Turn.ActiveSeat].ID == me.ID {
			return
		}
	}
	t.Fatalf("never reached %s on %s's turn", step, me.Name)
}

func f203Land(p *game.Player, name string) uuid.UUID {
	id := uuid.New()
	p.Library.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: "Basic Land — Forest", Owner: p.ID, Controller: p.ID})
	return id
}

func f203InZone(g *game.Game, id uuid.UUID, kind game.ZoneKind) bool {
	var ok bool
	g.ReadSnapshot(func() {
		if z := g.FindCardZoneForEffect(id); z != nil {
			ok = z.Kind == kind
		}
	})
	return ok
}

func f203Handcard(g *game.Game, p *game.Player, id uuid.UUID) game.Card {
	for _, c := range p.Hand.Cards {
		if c.InstanceID == id {
			return c
		}
	}
	return game.Card{}
}

// --- Vinesoul Spider --------------------------------------------------------

func TestF203VinesoulSpiderPutsARandomLandFromTheLibraryIntoTheGraveyard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.ApaPush(g, me.ID, me.ID, effectstest.ApaCreature("Vinesoul Spider", f203Vinesoul, 3, 2))
	bear := effectstest.SeedLibraryTop(me, "Library Bear", "Creature — Bear", "{1}{G}")
	l1, l2 := f203Land(me, "Forest A"), f203Land(me, "Forest B")
	f203AdvanceToMyNext(t, g, me, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	in := 0
	for _, id := range []uuid.UUID{l1, l2} {
		if f203InZone(g, id, game.ZoneGraveyard) {
			in++
		}
	}
	if in != 1 {
		t.Errorf("%d lands reached the graveyard, want exactly 1", in)
	}
	if !f203InZone(g, bear, game.ZoneLibrary) {
		t.Error("a nonland card left the library")
	}
}

func TestF203VinesoulSpiderWithNoLandInTheLibraryDoesNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.ApaPush(g, me.ID, me.ID, effectstest.ApaCreature("Vinesoul Spider", f203Vinesoul, 3, 2))
	bear := effectstest.SeedLibraryTop(me, "Library Bear", "Creature — Bear", "{1}{G}")
	f203AdvanceToMyNext(t, g, me, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	if !f203InZone(g, bear, game.ZoneLibrary) {
		t.Error("the only card left the library")
	}
}

// --- Fuel Tank Feaster ------------------------------------------------------

func TestF203FuelTankFeasterDiscountsAGreatestManaValueCreatureInHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.ApaPush(g, me.ID, me.ID, effectstest.ApaCreature("Fuel Tank Feaster", f203Feaster, 1, 3))
	big1 := effectstest.HandCardForTest(me, "Big One", "Creature — Giant", "")
	big2 := effectstest.HandCardForTest(me, "Big Two", "Creature — Giant", "")
	small := effectstest.HandCardForTest(me, "Small", "Creature — Elf", "")
	spell := effectstest.HandCardForTest(me, "Huge Spell", "Sorcery", "")
	g.WithWriteLock(func() {
		for i := range me.Hand.Cards {
			switch me.Hand.Cards[i].InstanceID {
			case big1, big2:
				me.Hand.Cards[i].ManaCost = "{4}{G}"
			case small:
				me.Hand.Cards[i].ManaCost = "{1}{G}"
			case spell:
				me.Hand.Cards[i].ManaCost = "{6}{G}"
			}
		}
	})
	f203AdvanceToMyNext(t, g, me, game.StepPrecombatMain)
	effectstest.PassPriorityAroundTable(t, g)
	got := map[uuid.UUID]int{}
	for _, id := range []uuid.UUID{big1, big2, small, spell} {
		c := f203Handcard(g, me, id)
		for _, p := range c.Perpetual {
			if p.Mod.Kind == game.ModPerpetualCostLess && p.Mod.Amount == 1 {
				got[id]++
			}
		}
	}
	if got[big1]+got[big2] != 1 {
		t.Errorf("the two greatest creature cards got %d discounts together, want exactly 1 (%v)", got[big1]+got[big2], got)
	}
	if got[small] != 0 || got[spell] != 0 {
		t.Errorf("a smaller creature or a noncreature card was discounted: %v", got)
	}
}

// --- Lumbering Lightshield --------------------------------------------------

func TestF203LumberingLightshieldRevealsARandomNonlandAndTaxesIt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%4]
	opp.Hand.Cards = nil
	spell := effectstest.PushCatalogHandCard(opp, "Their Spell", "Sorcery", "")
	land := effectstest.PushCatalogHandCard(opp, "Their Forest", "Basic Land — Forest", "")
	effectstest.CastCatalogSpell(t, g, "Lumbering Lightshield", "Creature — Illusion", f203Lightshield, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if p := effectstest.PassUntilPickTarget(t, g, me.ID); p != nil {
		effectstest.PickPlayer(t, g, me.ID, opp.ID)
	}
	effectstest.PassPriorityAroundTable(t, g)
	sc := f203Handcard(g, opp, spell)
	if len(sc.Perpetual) != 1 || sc.Perpetual[0].Mod.Kind != game.ModPerpetualCostMore || sc.Perpetual[0].Mod.Amount != 1 {
		t.Errorf("the nonland card's perpetual record is %+v, want costs {1} more", sc.Perpetual)
	}
	if !sc.KnownBy[me.ID] {
		t.Error("the chosen card was not revealed")
	}
	if lc := f203Handcard(g, opp, land); len(lc.Perpetual) != 0 || lc.KnownBy[me.ID] {
		t.Errorf("the land was touched: %+v", lc)
	}
}

// --- Ornate Imitations ------------------------------------------------------

func TestF203OrnateImitationsConjuresACreatureForEachManaValueUpToX(t *testing.T) {
	f205WithPool(t)
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.ApaMana(me, "G", "U", "C", "C", "C")
	f205Cast(t, g, me, "Ornate Imitations", "Sorcery", "{X}{G}{U}", f203Ornate, game.CastSpellParams{XValue: 3, Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	got := f205ConjuredOnBattlefield(g, me.ID)
	want := map[string]bool{"Creature One": true, "Creature Two": true, "Creature Three": true}
	if len(got) != len(want) {
		t.Fatalf("conjured %v, want %v", got, want)
	}
	for n := range want {
		if !got[n] {
			t.Errorf("conjured %v, missing %s", got, n)
		}
	}
}

func TestF203OrnateImitationsRefusesXOfZero(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.ApaMana(me, "G", "U")
	if _, err := effectstest.CastFromHandErr(g, me, "Ornate Imitations", "Sorcery", "{X}{G}{U}", f203Ornate, game.CastSpellParams{XValue: 0, Strict: true}); err == nil {
		t.Fatal("X of 0 was accepted")
	}
}

// --- Pool of Vigorous Growth ------------------------------------------------

func TestF203PoolOfVigorousGrowthCopiesARandomCreatureOfManaValueX(t *testing.T) {
	f205WithPool(t)
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	pool := effectstest.B12Push(g, me.ID, "Pool of Vigorous Growth", "Artifact", f203Pool, 0, 0)
	discard := effectstest.PushCatalogHandCard(me, "Discarded", "Sorcery", "")
	effectstest.ApaMana(me, "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, pool, 0, game.ActivateAbilityParams{Strict: true, XValue: 2, DiscardIDs: []uuid.UUID{discard}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.IsToken() && c.Name == "Creature Two" {
			n++
		}
	}
	if n != 1 {
		t.Errorf("%d Creature Two tokens, want 1", n)
	}
	if !f203InZone(g, discard, game.ZoneGraveyard) {
		t.Error("the discard cost was not paid")
	}
}

func TestF203PoolOfVigorousGrowthIsASorceryAndNeedsADiscard(t *testing.T) {
	f205WithPool(t)
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	pool := effectstest.B12Push(g, me.ID, "Pool of Vigorous Growth", "Artifact", f203Pool, 0, 0)
	effectstest.ApaMana(me, "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, pool, 0, game.ActivateAbilityParams{Strict: true, XValue: 2}); err == nil {
		t.Fatal("activated with nothing to discard")
	}
}

// --- Fear of Change ---------------------------------------------------------

func TestF203FearOfChangeExilesACreatureAndConjuresOneTwoManaValuesHigher(t *testing.T) {
	f205WithPool(t)
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.B12Creature(g, me.ID, "Sacrificed Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == bear {
				g.Battlefield.Cards[i].ManaCost = "{1}{G}"
			}
		}
	})
	effectstest.CastCatalogSpell(t, g, "Fear of Change", "Enchantment Creature — Nightmare", f203FearChange, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if legs := effectstest.AnswerPermanentPicks(t, g, me.ID, map[uuid.UUID][]uuid.UUID{me.ID: {bear}}); legs == 0 {
		t.Fatal("no permanent prompt was answered")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if f203InZone(g, bear, game.ZoneBattlefield) {
		t.Error("the chosen creature was not exiled")
	}
	if !f203InZone(g, bear, game.ZoneExile) {
		t.Error("the chosen creature is not in exile")
	}
	if got := f205ConjuredOnBattlefield(g, me.ID); len(got) != 1 || !got["Creature Four"] {
		t.Errorf("conjured %v, want only Creature Four (2 + mana value 2)", got)
	}
}

func TestF203FearOfChangeWithNoOtherCreatureDoesNothing(t *testing.T) {
	f205WithPool(t)
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.CastCatalogSpell(t, g, "Fear of Change", "Enchantment Creature — Nightmare", f203FearChange, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if got := f205ConjuredOnBattlefield(g, me.ID); len(got) != 0 {
		t.Errorf("conjured %v with nothing to exile", got)
	}
}

// --- Fear of Ridicule -------------------------------------------------------

func TestF203FearOfRidiculeGivesEnchantmentCreaturesMenace(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	fear := effectstest.B12Push(g, me.ID, "Fear of Ridicule", "Enchantment Creature — Nightmare", f203FearRidic, 2, 3)
	ench := effectstest.B12Creature(g, me.ID, "Enchanted Bear", "Enchantment Creature — Bear", 2, 2)
	plain := effectstest.B12Creature(g, me.ID, "Plain Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, g.Seats[1].ID, "Their Enchanted", "Enchantment Creature — Bear", 2, 2)
	for id, want := range map[uuid.UUID]bool{fear: true, ench: true, plain: false, theirs: false} {
		if got := effectstest.HasEffectiveKeyword(t, g, id, "menace"); got != want {
			t.Errorf("menace on %s = %v, want %v", id, got, want)
		}
	}
}

func TestF203FearOfRidiculeExilesARandomCreatureCardAndMakesAOneOneCopy(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "Fear of Ridicule", "Enchantment Creature — Nightmare", f203FearRidic, 2, 3)
	atk := effectstest.B12Creature(g, me.ID, "Enchanted Bear", "Enchantment Creature — Bear", 2, 2)
	effectstest.SeedLibraryTop(opp, "Their Spell", "Sorcery", "{1}")
	dragon := uuid.New()
	g.WithWriteLock(func() {
		opp.Library.PushTop(game.Card{InstanceID: dragon, Name: "Library Dragon", TypeLine: "Creature — Dragon", ManaCost: "{4}{R}{R}", Power: 5, Toughness: 5, Owner: opp.ID, Controller: opp.ID})
	})
	effectstest.B784AttackEach(t, g, [2]uuid.UUID{atk, opp.ID})
	effectstest.PassPriorityAroundTable(t, g)
	if !f203InZone(g, dragon, game.ZoneExile) {
		t.Fatal("the creature card was not exiled from the library")
	}
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.IsToken() && c.Name == "Library Dragon" && c.Controller == me.ID {
			n++
			if c.Power != 1 || c.Toughness != 1 {
				t.Errorf("the token is %d/%d, want 1/1", c.Power, c.Toughness)
			}
			if !c.IsCreature() || !c.IsEnchantment() {
				t.Errorf("the token is %q, want an enchantment creature", c.TypeLine)
			}
		}
	}
	if n != 1 {
		t.Errorf("%d tokens copying the exiled card, want 1", n)
	}
}

func TestF203FearOfRidiculeIgnoresACreatureThatIsNotAnEnchantment(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "Fear of Ridicule", "Enchantment Creature — Nightmare", f203FearRidic, 2, 3)
	atk := effectstest.B12Creature(g, me.ID, "Plain Bear", "Creature — Bear", 2, 2)
	dragon := uuid.New()
	g.WithWriteLock(func() {
		opp.Library.PushTop(game.Card{InstanceID: dragon, Name: "Library Dragon", TypeLine: "Creature — Dragon", ManaCost: "{4}{R}{R}", Power: 5, Toughness: 5, Owner: opp.ID, Controller: opp.ID})
	})
	effectstest.B784AttackEach(t, g, [2]uuid.UUID{atk, opp.ID})
	effectstest.PassPriorityAroundTable(t, g)
	if f203InZone(g, dragon, game.ZoneExile) {
		t.Error("a non-enchantment creature triggered the ability")
	}
}
