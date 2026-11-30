package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b882_test.go — Legends, batch 882 (#5639): mana and ramp, enters and
// dies triggers. Each test plays the real catalog entry.

const (
	oldB882EnergyTap = "106ae855-574b-411d-8689-cbb9eeb4f602"
	oldB882Riven     = "2742d506-897f-4d30-ba43-ce0374984849"
	oldB882Sunastian = "3d6314b5-3ace-4793-9549-7b17db2a735d"
	oldB882Lucrezia  = "dd1d21f5-f5cd-43e4-8155-3cca85da80a9"
	oldB882Sprites   = "fc5e42b5-4da2-4777-828b-138c0a5d234f"
	oldB882Arena     = "12584f75-77c1-4b6b-ae9d-1882792b6b94"
	oldB882Wood      = "2b6da458-e075-4696-a74f-c8846e0cc370"
	oldB882Mold      = "7ce9513e-50f3-4d36-889b-b180a8a16252"
	oldB882Hag       = "e0165326-f1a6-4fc0-94c1-4b33f24d36f5"
	oldB882Mummy     = "f5f2c98c-dd89-4b60-83e5-07f5fdc699ef"
)

func TestOldB882EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		oldB882EnergyTap: "Energy Tap", oldB882Riven: "Riven Turnbull", oldB882Sunastian: "Sunastian Falconer",
		oldB882Lucrezia: "Princess Lucrezia", oldB882Sprites: "Fire Sprites", oldB882Arena: "Arena of the Ancients",
		oldB882Wood: "Wood Elemental", oldB882Mold: "Mold Demon", oldB882Hag: "Brine Hag", oldB882Mummy: "Cyclopean Mummy",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %v, caveats %v; want Full with none", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func TestOldB882EnergyTapAddsColourlessEqualToTheManaValue(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	big := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Big Bear", TypeLine: "Creature — Bear", ManaCost: "{3}{G}{G}", Power: 4, Toughness: 4,
		Owner: me.ID, Controller: me.ID,
	})
	tapped := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Tired Bear", TypeLine: "Creature — Bear", ManaCost: "{2}", Power: 2, Toughness: 2,
		Owner: me.ID, Controller: me.ID, Tapped: true,
	})
	theirs := effectstest.B12Creature(g, g.Seats[(g.Turn.ActiveSeat+1)%4].ID, "Their Bear", "Creature — Bear", 2, 2)
	for _, bad := range []uuid.UUID{tapped, theirs} {
		id := uuid.New()
		me.Hand.PushTop(game.Card{InstanceID: id, Name: "Energy Tap", TypeLine: "Sorcery", OracleID: oldB882EnergyTap, Owner: me.ID, Controller: me.ID})
		effectstest.AdvanceToMain(t, g)
		if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bad}}}); err == nil {
			t.Error("Energy Tap accepted a tapped creature or one an opponent controls")
		}
	}
	effectstest.CastCatalogSpell(t, g, "Energy Tap", "Sorcery", oldB882EnergyTap, []game.TargetRef{{Kind: game.TargetCard, ID: big}})
	effectstest.PassPriorityAroundTable(t, g)
	if c, ok := g.LookupCardForEffect(big); !ok || !c.Tapped {
		t.Error("the creature was not tapped")
	}
	if got := me.ManaPool.CountColor("C"); got != 5 {
		t.Errorf("%d colourless mana in the pool, want 5 (the creature's mana value)", got)
	}
}

func TestOldB882TapManaCreatures(t *testing.T) {
	for _, tc := range []struct {
		oracle, name, line string
		color              string
		want               int
	}{
		{oldB882Riven, "Riven Turnbull", "Legendary Creature — Human Advisor", "B", 1},
		{oldB882Sunastian, "Sunastian Falconer", "Legendary Creature — Human Shaman", "C", 2},
		{oldB882Lucrezia, "Princess Lucrezia", "Legendary Creature — Human Wizard", "U", 1},
	} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		id := effectstest.B12Push(g, me.ID, tc.name, tc.line, tc.oracle, 4, 4)
		effectstest.ActivateManaFor(t, g, me.ID, id, 0, game.ManaAbilityParams{})
		if got := me.ManaPool.CountColor(tc.color); got != tc.want {
			t.Errorf("%s: %d %s mana, want %d", tc.name, got, tc.color, tc.want)
		}
		if err := g.ActivateManaAbility(me.ID, id, 0, game.ManaAbilityParams{}); err == nil {
			t.Errorf("%s tapped for mana twice", tc.name)
		}
	}
}

func TestOldB882FireSpritesFilterGreenIntoRed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	id := effectstest.B12Push(g, me.ID, "Fire Sprites", "Creature — Faerie", oldB882Sprites, 1, 1)
	if err := g.ActivateManaAbility(me.ID, id, 0, game.ManaAbilityParams{}); err == nil {
		t.Fatal("Fire Sprites tapped for mana without paying {G}")
	}
	effectstest.FloatMana(t, g, me, "{G}")
	effectstest.ActivateManaFor(t, g, me.ID, id, 0, game.ManaAbilityParams{})
	if got := me.ManaPool.CountColor("R"); got != 1 {
		t.Errorf("%d red mana, want 1", got)
	}
	if got := me.ManaPool.CountColor("G"); got != 0 {
		t.Errorf("%d green mana left, want the {G} spent", got)
	}
	if !effectstest.HasEffectiveKeyword(t, g, id, "flying") {
		t.Error("Fire Sprites lost flying")
	}
}

func TestOldB882ArenaTapsEveryLegendAndKeepsThemTapped(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mine := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "My Legend", TypeLine: "Legendary Creature — Human",
		Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	theirs := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Their Legend", TypeLine: "Legendary Creature — Human",
		Power: 2, Toughness: 2, Owner: opp.ID, Controller: opp.ID})
	plain := effectstest.B12Creature(g, me.ID, "Plain Bear", "Creature — Bear", 2, 2)
	effectstest.CastCatalogSpell(t, g, "Arena of the Ancients", "Artifact", oldB882Arena, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	tappedOf := func(id uuid.UUID) bool {
		c, ok := g.LookupCardForEffect(id)
		return ok && c.Tapped
	}
	if !tappedOf(mine) || !tappedOf(theirs) {
		t.Error("a legendary creature was not tapped by the enters trigger")
	}
	if tappedOf(plain) {
		t.Error("a nonlegendary creature was tapped")
	}
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	if g.Turn.ActiveSeat != 0 {
		effectstest.AdvanceToUpkeepOf(t, g, 0)
		effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	}
	if !tappedOf(mine) {
		t.Error("a legendary creature untapped during its controller's untap step")
	}
}

func TestOldB882WoodElementalSizeIsTheForestsSacrificed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	var forests []uuid.UUID
	for i := 0; i < 3; i++ {
		forests = append(forests, effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"}))
	}
	tapped := effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest", Tapped: true})
	id := effectstest.CastCatalogSpell(t, g, "Wood Elemental", "Creature — Elemental", oldB882Wood, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if err := tryEntryChoice(t, g, me.ID, tapped); err == nil {
		t.Error("a tapped Forest was offered")
	}
	effectstest.AnswerEntryChoice(t, g, game.PendingChoiceEntrySacrifice, me.ID, forests[0], forests[1])
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(id) {
		t.Fatal("Wood Elemental did not stay")
	}
	if g.Battlefield.Contains(forests[0]) || g.Battlefield.Contains(forests[1]) || !g.Battlefield.Contains(forests[2]) || !g.Battlefield.Contains(tapped) {
		t.Error("the wrong Forests were sacrificed")
	}
	if p, th := effectstest.PtOf(t, g, id); p != 2 || th != 2 {
		t.Errorf("Wood Elemental is %d/%d, want 2/2", p, th)
	}
}

func tryEntryChoice(t *testing.T, g *game.Game, chooser uuid.UUID, pick uuid.UUID) error {
	t.Helper()
	c := effectstest.EntryChoiceOfKind(g, game.PendingChoiceEntrySacrifice, chooser)
	if c == nil {
		t.Fatal("no sacrifice prompt")
	}
	return g.ResolveChooseCards(c.ID, chooser, []uuid.UUID{pick})
}

func TestOldB882WoodElementalSacrificingNothingLeavesItAZeroZero(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
	id := effectstest.CastCatalogSpell(t, g, "Wood Elemental", "Creature — Elemental", oldB882Wood, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerEntryChoice(t, g, game.PendingChoiceEntrySacrifice, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	if g.Battlefield.Contains(id) {
		if p, th := effectstest.PtOf(t, g, id); p != 0 || th != 0 {
			t.Errorf("Wood Elemental that sacrificed nothing is %d/%d, want 0/0", p, th)
		}
	}
}

func oldB882Swamps(g *game.Game, me *game.Player, n int) []uuid.UUID {
	var out []uuid.UUID
	for i := 0; i < n; i++ {
		out = append(out, effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Swamp", TypeLine: "Basic Land — Swamp"}))
	}
	return out
}

func TestOldB882MoldDemonIsSacrificedWithoutTwoSwamps(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	swamps := oldB882Swamps(g, me, 1)
	demon := effectstest.CastCatalogSpell(t, g, "Mold Demon", "Creature — Fungus Demon", oldB882Mold, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(demon) {
		t.Error("Mold Demon stayed with one Swamp")
	}
	if !g.Battlefield.Contains(swamps[0]) {
		t.Error("the lone Swamp was sacrificed")
	}
}

func TestOldB882MoldDemonStaysForTwoSacrificedSwamps(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	swamps := oldB882Swamps(g, me, 3)
	demon := effectstest.CastCatalogSpell(t, g, "Mold Demon", "Creature — Fungus Demon", oldB882Mold, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerOptionPick(t, g, me.ID, 0)
	effectstest.AnswerPermanentPicks(t, g, me.ID, map[uuid.UUID][]uuid.UUID{me.ID: swamps[:2]})
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(demon) {
		t.Fatal("Mold Demon was sacrificed after two Swamps were")
	}
	if g.Battlefield.Contains(swamps[0]) || g.Battlefield.Contains(swamps[1]) || !g.Battlefield.Contains(swamps[2]) {
		t.Error("the wrong Swamps were sacrificed")
	}
}

func TestOldB882MoldDemonMaySacrificeItselfInstead(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	swamps := oldB882Swamps(g, me, 2)
	demon := effectstest.CastCatalogSpell(t, g, "Mold Demon", "Creature — Fungus Demon", oldB882Mold, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerOptionPick(t, g, me.ID, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(demon) || !g.Battlefield.Contains(swamps[0]) || !g.Battlefield.Contains(swamps[1]) {
		t.Error("choosing the Demon should sacrifice only the Demon")
	}
}

func TestOldB882BrineHagShrinksEveryCreatureThatDamagedItForGood(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%4]
	hag := effectstest.B12Push(g, me.ID, "Brine Hag", "Creature — Hag", oldB882Hag, 2, 2)
	a := effectstest.B12Creature(g, opp.ID, "Biter A", "Creature — Bear", 5, 5)
	b := effectstest.B12Creature(g, opp.ID, "Biter B", "Creature — Bear", 4, 4)
	bystander := effectstest.B12Creature(g, opp.ID, "Bystander", "Creature — Bear", 3, 3)
	effectstest.Pr6Damage(t, g, a, hag, 1)
	effectstest.Pr6Damage(t, g, b, hag, 1)
	if g.Battlefield.Contains(hag) {
		t.Fatal("the Hag survived")
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{a, b} {
		if p, th := effectstest.PtOf(t, g, id); p != 0 || th != 2 {
			t.Errorf("a creature that damaged the Hag is %d/%d, want 0/2", p, th)
		}
	}
	if p, th := effectstest.PtOf(t, g, bystander); p != 3 || th != 3 {
		t.Errorf("the bystander is %d/%d, want 3/3", p, th)
	}
	// "Indefinitely": it outlasts the turn, and a counter still counts on top of the base.
	g.WithWriteLock(func() { g.Turn.Seq++; g.ClearEndOfTurnScopedStaticsLocked() })
	if p, th := effectstest.PtOf(t, g, a); p != 0 || th != 2 {
		t.Errorf("after end of turn the creature is %d/%d, want 0/2", p, th)
	}
}

func TestOldB882CyclopeanMummyIsExiledWhenItDies(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%4]
	mummy := effectstest.B12Push(g, me.ID, "Cyclopean Mummy", "Creature — Zombie", oldB882Mummy, 2, 1)
	biter := effectstest.B12Creature(g, opp.ID, "Biter", "Creature — Bear", 2, 2)
	effectstest.Pr6Damage(t, g, biter, mummy, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(mummy) {
		t.Fatal("the Mummy survived")
	}
	if !effectstest.InExile(g, mummy) {
		t.Error("the Mummy was not exiled")
	}
}
