package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	oldC001Admonition = "78a7bb30-fc60-410c-b086-862b5521c1aa"
	oldC001Battle     = "9b544415-841d-4038-841b-efb0cede5c24"
	oldC001Bearscape  = "7e481e22-4122-4259-8978-4727eb307195"
	oldC001Bitter     = "c02fdb2e-10bb-49fc-bce0-b31b6fad8e38"
	oldC001Delay      = "983caa3f-7089-4e66-825d-4086a5adb9bb"
	oldC001Dosan      = "70e4025f-41de-4b47-a590-3c922dc1e209"
	oldC001Dovescape  = "d9f4af37-c85e-44ab-9fea-3c67e2f3cf27"
	oldC001Vanguard   = "4163aa30-7e3d-424f-b003-f4a300f0071e"
	oldC001Essence    = "1f35f5e3-ddd1-4293-96f8-1181bbda77eb"
	oldC001Cultural   = "c85ba59f-2851-4c75-86db-da798334850c"
)

func TestOldC001CardsAreRegisteredAndWhole(t *testing.T) {
	for oracle, name := range map[string]string{
		oldC001Admonition: "Admonition Angel", oldC001Battle: "Battle of Wits",
		oldC001Bearscape: "Bearscape", oldC001Bitter: "Bitter Ordeal", oldC001Delay: "Delay",
		oldC001Dosan: "Dosan the Falling Leaf", oldC001Dovescape: "Dovescape",
		oldC001Vanguard: "Elvish Vanguard", oldC001Essence: "Essence Sliver", oldC001Cultural: "Cultural Exchange",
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

func TestOldC001ElvishVanguardGrowsForEveryOtherElf(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%4]
	v := effectstest.B12Push(g, me.ID, "Elvish Vanguard", "Creature — Elf Warrior", oldC001Vanguard, 1, 1)
	effectstest.CastAndResolveCreature(t, g, "Llanowar Elf", "Creature — Elf Druid", "")
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountersOn(g, v, game.CounterPlusOne); n != 1 {
		t.Fatalf("after an Elf entered, Vanguard has %d +1/+1 counters, want 1", n)
	}
	effectstest.B12Creature(g, opp.ID, "Their Elf", "Creature — Elf", 1, 1)
	effectstest.CastAndResolveCreature(t, g, "Grizzly Bears", "Creature — Bear", "")
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountersOn(g, v, game.CounterPlusOne); n != 1 {
		t.Fatalf("a Bear entering gave Vanguard counters: %d, want 1", n)
	}
}

func TestOldC001DosanShutsEveryoneElsesWindows(t *testing.T) {
	spec, ok := effects.Lookup(oldC001Dosan)
	if !ok || len(spec.CastTimings) != 1 || spec.CastTimings[0].Timing != game.TimingYourTurnOnly ||
		spec.CastTimings[0].Affects != game.TimingAffectsEachPlayer {
		t.Fatalf("Dosan's cast timing = %+v", spec.CastTimings)
	}
}

func TestOldC001BearscapeExilesTwoGraveyardCardsForABear(t *testing.T) {
	g, me, _ := effectstest.ExileCostTable(t)
	b := effectstest.PushCatalogPermanent(g, me.ID, "Bearscape", "Enchantment", oldC001Bearscape, false)
	x := effectstest.PushGraveyardCardTyped(me, "Spent Spell", "Sorcery")
	y := effectstest.PushGraveyardCardTyped(me, "Dead Bear", "Creature — Bear")
	effectstest.FloatMana(t, g, me, "{G}{G}")
	if err := g.ActivateCatalogAbility(me.ID, b, 0, game.ActivateAbilityParams{ExileIDs: []uuid.UUID{x}}); err == nil {
		t.Fatal("one card paid for two")
	}
	if err := g.ActivateCatalogAbility(me.ID, b, 0, game.ActivateAbilityParams{ExileIDs: []uuid.UUID{x, y}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountTokensNamed2(g, me.ID, "Bear"); n != 1 {
		t.Fatalf("Bears = %d, want 1", n)
	}
	for _, id := range []uuid.UUID{x, y} {
		if z := g.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneExile {
			t.Errorf("card %s is in %v, want exile", id, z)
		}
	}
}

func TestOldC001DelayExilesTheSpellWithThreeTimeCountersAndSuspend(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	bolt := effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle,
		[]game.TargetRef{{Kind: game.TargetPlayer, ID: g.Seats[1].ID}})
	effectstest.CastCatalogSpell(t, g, "Delay", "Instant", oldC001Delay, []game.TargetRef{effectstest.RprB30Ref(bolt)})
	effectstest.PassPriorityAroundTable(t, g)
	if z := g.FindCardZoneForEffect(bolt); z == nil || z.Kind != game.ZoneExile {
		t.Fatalf("the countered spell is in %v, want exile", z)
	}
	if g.Seats[1].Life != 40 {
		t.Errorf("the opponent took damage: %d", g.Seats[1].Life)
	}
	var counters int
	var granted bool
	g.WithWriteLock(func() {
		c, ok := g.LookupCardForEffect(bolt)
		if !ok {
			t.Fatal("the exiled spell is not found")
		}
		counters = c.Counters[game.CounterTime]
		granted = game.CardHasSuspend(c)
	})
	if counters != 3 || !granted {
		t.Errorf("exiled spell has %d time counters and suspend=%v, want 3 and true", counters, granted)
	}
}

func TestOldC001DovescapeCountersANoncreatureSpellAndPaysItsCasterBirds(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%4]
	effectstest.B12Push(g, opp.ID, "Dovescape", "Enchantment", oldC001Dovescape, 0, 0)
	// A mana value 3 spell: three Birds.
	bolt := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: bolt, Name: "Lightning Bolt", TypeLine: "Instant", OracleID: effectstest.LightningBoltOracle,
		ManaCost: "{2}{R}", Owner: me.ID, Controller: me.ID})
	effectstest.FloatMana(t, g, me, "{R}{R}{R}")
	if err := g.CastSpell(me.ID, bolt, game.CastSpellParams{Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}}); err != nil {
		t.Fatalf("CastSpell: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if z := g.FindCardZoneForEffect(bolt); z == nil || z.Kind != game.ZoneGraveyard {
		t.Fatalf("the countered Bolt is in %v, want the graveyard", z)
	}
	if opp.Life != 40 {
		t.Errorf("the Bolt resolved: opponent life %d", opp.Life)
	}
	if n := effectstest.CountTokensNamed2(g, me.ID, "Bird"); n != 3 {
		t.Errorf("the caster has %d Birds, want 3 (a mana value 3 spell)", n)
	}
	if n := effectstest.CountTokensNamed2(g, opp.ID, "Bird"); n != 0 {
		t.Errorf("Dovescape's controller got %d Birds, want 0", n)
	}
}

func TestOldC001EssenceSliverGainsForEverySliversDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%4]
	effectstest.B12Push(g, me.ID, "Essence Sliver", "Creature — Sliver", oldC001Essence, 3, 3)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Sliver", "Creature — Sliver", 2, 2)
	bear := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	before := opp.Life
	effectstest.P2Ping(t, g, theirs, me.ID, 2)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != before+2 {
		t.Fatalf("opponent life %d, want %d: the Sliver's controller gains that much", opp.Life, before+2)
	}
	effectstest.P2Ping(t, g, bear, me.ID, 2)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != before+2 {
		t.Fatalf("a Bear's damage gained life: %d", opp.Life)
	}
}

func TestOldC001AdmonitionAngelExilesOnLandfallAndReturnsEverythingWhenItLeaves(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%4]
	angel := effectstest.B12Push(g, me.ID, "Admonition Angel", "Creature — Angel", oldC001Admonition, 6, 6)
	theirs := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Their Ogre", TypeLine: "Creature — Ogre", OracleID: uuid.NewString(),
		Power: 4, Toughness: 4, Owner: opp.ID, Controller: opp.ID,
	})
	effectstest.PlayLandFromHand(t, g, "Forest", "")
	effectstest.PickCard(t, g, me.ID, theirs)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if z := g.FindCardZoneForEffect(theirs); z == nil || z.Kind != game.ZoneExile {
		t.Fatalf("the targeted creature is in %v, want exile", z)
	}
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}, angel); err != nil {
		t.Fatalf("MoveCardByID: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	// It comes back as a new object (CR 400.7), under its owner's control.
	if n := effectstest.CountBattlefieldNamed(g, opp.ID, "Their Ogre"); n != 1 {
		t.Fatalf("after the Angel left, %d Ogres are on the battlefield under their owner, want 1", n)
	}
}

func TestOldC001BattleOfWitsWinsOnlyWithTwoHundredCards(t *testing.T) {
	for _, n := range []int{199, 200} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.B12Push(g, me.ID, "Battle of Wits", "Enchantment", oldC001Battle, 0, 0)
		for len(me.Library.Cards) < n {
			effectstest.PushLibraryTyped(me, "Filler", "Land")
		}
		for len(me.Library.Cards) > n {
			me.Library.Cards = me.Library.Cards[1:]
		}
		effectstest.B12ToMyNextUpkeep(t, g)
		effectstest.PassPriorityAroundTable(t, g)
		over := g.Outcome != nil
		if over != (n == 200) {
			t.Errorf("with %d cards in the library the game is over = %v", n, over)
		}
	}
}

func TestOldC001BitterOrdealExilesACardFromTheTargetsLibrary(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.SeedLibrary(opp, "A", "B", "C")
	before := opp.Library.Size()
	effectstest.CastCatalogSpell(t, g, "Bitter Ordeal", "Sorcery", oldC001Bitter, effectstest.PlayerRefs(opp.ID))
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.SearchChoiceFor(g, me.ID)
	if pick == nil {
		t.Fatal("the caster was not asked to search the target's library")
	}
	var ids []uuid.UUID
	for _, id := range pick.SearchCards {
		if len(ids) < 1 {
			ids = append(ids, id)
		}
	}
	effectstest.AnswerSearchByID(t, g, me.ID, ids...)
	effectstest.PassPriorityAroundTable(t, g)
	if got := opp.Library.Size(); got != before-1 {
		t.Errorf("the library has %d cards, want %d", got, before-1)
	}
	if z := g.FindCardZoneForEffect(ids[0]); z == nil || z.Kind != game.ZoneExile {
		t.Errorf("the found card is in %v, want exile", z)
	}
}

func TestOldC001CulturalExchangeSwapsTheSameNumberOfCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, a, b := g.Seats[0], g.Seats[1], g.Seats[2]
	a1 := effectstest.B12Creature(g, a.ID, "A One", "Creature — Bear", 1, 1)
	a2 := effectstest.B12Creature(g, a.ID, "A Two", "Creature — Bear", 2, 2)
	b1 := effectstest.B12Creature(g, b.ID, "B One", "Creature — Ogre", 3, 3)
	b2 := effectstest.B12Creature(g, b.ID, "B Two", "Creature — Ogre", 4, 4)
	mine := effectstest.B12Creature(g, me.ID, "My Own", "Creature — Elf", 1, 1)
	effectstest.CastCatalogSpell(t, g, "Cultural Exchange", "Sorcery", oldC001Cultural,
		[]game.TargetRef{{Kind: game.TargetPlayer, ID: a.ID}, {Kind: game.TargetPlayer, ID: b.ID}})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, a1)
	effectstest.AnswerChooseCards(t, g, me.ID, b2)
	effectstest.PassPriorityAroundTable(t, g)
	for id, want := range map[uuid.UUID]uuid.UUID{a1: b.ID, b2: a.ID, a2: a.ID, b1: b.ID, mine: me.ID} {
		if c := effectstest.B12Card(t, g, id); c.Controller != want {
			t.Errorf("%s is controlled by %s, want %s", c.Name, c.Controller, want)
		}
	}
}
