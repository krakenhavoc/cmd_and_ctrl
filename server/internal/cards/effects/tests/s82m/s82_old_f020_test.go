package testss82m

import (
	"strconv"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f020_test.go — Unglued and Unknown Event dice cards (S82 gap7
// batch f020).

const (
	f020Lich       = "749062ae-5a8d-4b99-8b86-4007bd3273aa"
	f020Monopoly   = "9537cca4-7c58-4f89-95f0-f5186d04c025"
	f020ChickenEgg = "3593754d-df62-4ee0-80df-0c3fb057816a"
	f020KrazyKow   = "8b0ae835-df89-4b02-9fe6-0ae2f66405bd"
	f020SparkFiend = "97e2f8a3-dec4-4a45-a463-78d23fc03f0d"
)

func TestF020CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f020Lich: "Everlasting Lich", f020Monopoly: "Mr. Monopoly, On the Go", f020ChickenEgg: "Chicken Egg",
		f020KrazyKow: "Krazy Kow", f020SparkFiend: "Spark Fiend",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered %v, %q %s", name, ok, spec.Name, spec.Completeness)
		}
	}
}

// f020Rolls finds an RNG key under which `source`'s successive rolls of n
// d6 each satisfy the matching predicate, and returns a fresh table seeded
// with it.
func f020Rolls(t *testing.T, source uuid.UUID, n int, wants ...func(sum int) bool) *game.Game {
	t.Helper()
	probe := effectstest.NewCatalogGame(t)
	for k := 0; k < 65536; k++ {
		key := [32]byte{byte(k), byte(k >> 8), 1}
		probe.SetRNGKeyForTest(key)
		ok := true
		probe.WithWriteLock(func() {
			for _, want := range wants {
				rolls, _ := probe.RollDiceForEffect(game.RandomDraw{Player: probe.Seats[0].ID, Source: source}, 6, n)
				sum := 0
				for _, r := range rolls {
					sum += r
				}
				if len(rolls) != n || !want(sum) {
					ok = false
					return
				}
			}
		})
		if ok {
			g := effectstest.NewCatalogGame(t)
			g.SetRNGKeyForTest(key)
			effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
			return g
		}
	}
	t.Fatal("no key gives the wanted rolls")
	return nil
}

func f020Is(want int) func(int) bool { return func(s int) bool { return s == want } }
func f020Not(vs ...int) func(int) bool {
	return func(s int) bool {
		for _, v := range vs {
			if s == v {
				return false
			}
		}
		return true
	}
}

// --- Everlasting Lich ----------------------------------------------------

func f020Lichen(g *game.Game, oracle string) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Everlasting Lich", TypeLine: "Creature — Zombie", OracleID: oracle,
		Power: 4, Toughness: 0, PrintedPTKnown: true, Owner: g.Seats[0].ID, Controller: g.Seats[0].ID,
	})
}

func TestF020EverlastingLichStaysAtZeroToughness(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	lich := f020Lichen(g, f020Lich)
	g.RunStateChecksForTest()
	if effectstest.FindBattlefieldCardForTest(g, lich) == nil {
		t.Fatal("the 4/0 Lich went to the graveyard for having 0 toughness")
	}
	if !effectstest.HasEffectiveKeyword(t, g, lich, "indestructible") {
		t.Error("no indestructible")
	}
	var cantSac bool
	g.ReadSnapshot(func() { cantSac = g.CantBeSacrificedForEffect(lich) })
	if !cantSac {
		t.Error("it can be sacrificed")
	}
}

func TestF020ABlankLichAtZeroToughnessDies(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	vanilla := f020Lichen(g, "")
	g.RunStateChecksForTest()
	if effectstest.FindBattlefieldCardForTest(g, vanilla) != nil {
		t.Error("a 4/0 without the ability should be put into the graveyard")
	}
}

func TestF020EverlastingLichSurvivesDamageAndRefusesToBeSacrificed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	lich := f020Lichen(g, f020Lich)
	g.WithWriteLock(func() { _ = g.DealDamageToCreatureForEffect(uuid.New(), lich, 5) })
	g.RunStateChecksForTest()
	if effectstest.FindBattlefieldCardForTest(g, lich) == nil {
		t.Error("the Lich was destroyed by damage")
	}
	g.WithWriteLock(func() {
		_ = g.SacrificePermanentForEffect(lich)
	})
	if effectstest.FindBattlefieldCardForTest(g, lich) == nil {
		t.Error("the Lich was sacrificed")
	}
}

// --- Chicken Egg ---------------------------------------------------------

// f020Upkeep begins an upkeep of the given seat now, so the rolls that
// follow come straight off the stream the test rigged.
func f020Upkeep(t *testing.T, g *game.Game, seat int) {
	t.Helper()
	g.WithWriteLock(func() { g.EmitEvent(game.Event{Kind: game.EventBeginUpkeep, Actor: g.Seats[seat].ID}) })
	effectstest.PassPriorityAroundTable(t, g)
}

func TestF020ChickenEggHatchesOnASix(t *testing.T) {
	for _, tc := range []struct {
		roll  int
		hatch bool
	}{{6, true}, {5, false}, {1, false}} {
		id := uuid.New()
		g := f020Rolls(t, id, 1, f020Is(tc.roll))
		effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
			InstanceID: id, Name: "Chicken Egg", TypeLine: "Creature — Egg", OracleID: f020ChickenEgg,
			Power: 0, Toughness: 1, Owner: g.Seats[0].ID, Controller: g.Seats[0].ID,
		})
		f020Upkeep(t, g, 0)
		gone := effectstest.FindBattlefieldCardForTest(g, id) == nil
		bird := effectstest.FrTokens(g, g.Seats[0].ID, "Giant Bird")
		if gone != tc.hatch || (bird == 1) != tc.hatch {
			t.Errorf("roll %d: Egg gone %v, Giant Birds %d, hatch %v", tc.roll, gone, bird, tc.hatch)
		}
	}
}

func TestF020ChickenEggRollsOnlyOnYourUpkeep(t *testing.T) {
	id := uuid.New()
	g := f020Rolls(t, id, 1, f020Is(6))
	effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: id, Name: "Chicken Egg", TypeLine: "Creature — Egg", OracleID: f020ChickenEgg,
		Power: 0, Toughness: 1, Owner: g.Seats[0].ID, Controller: g.Seats[0].ID,
	})
	f020Upkeep(t, g, 1)
	if effectstest.FindBattlefieldCardForTest(g, id) == nil {
		t.Error("the Egg rolled on an opponent's upkeep")
	}
}

// --- Krazy Kow -----------------------------------------------------------

func TestF020KrazyKowExplodesOnAOne(t *testing.T) {
	for _, roll := range []int{1, 2} {
		id := uuid.New()
		g := f020Rolls(t, id, 1, f020Is(roll))
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
			InstanceID: id, Name: "Krazy Kow", TypeLine: "Creature — Cow", OracleID: f020KrazyKow,
			Power: 3, Toughness: 3, Owner: me.ID, Controller: me.ID,
		})
		bystander := effectstest.PushVanillaCreature(g, opp.ID, "Bystander", 2, 2)
		survivor := effectstest.PushVanillaCreature(g, opp.ID, "Big", 2, 4)
		lives := []int{me.Life, opp.Life}
		f020Upkeep(t, g, 0)
		g.RunStateChecksForTest()
		exploded := roll == 1
		if (effectstest.FindBattlefieldCardForTest(g, id) == nil) != exploded {
			t.Errorf("roll %d: Kow gone = %v", roll, !exploded)
		}
		if exploded {
			if effectstest.FindBattlefieldCardForTest(g, bystander) != nil {
				t.Error("3 damage to each creature should kill the 2/2")
			}
			if effectstest.FindBattlefieldCardForTest(g, survivor) == nil {
				t.Error("the 2/4 survives 3 damage")
			}
			if me.Life != lives[0]-3 || opp.Life != lives[1]-3 {
				t.Errorf("each player takes 3: %d, %d (from %v)", me.Life, opp.Life, lives)
			}
		} else if me.Life != lives[0] || opp.Life != lives[1] || effectstest.FindBattlefieldCardForTest(g, bystander) == nil {
			t.Errorf("a roll of %d did something", roll)
		}
	}
}

// --- Spark Fiend ---------------------------------------------------------

func f020Fiend(t *testing.T, g *game.Game, id uuid.UUID) {
	t.Helper()
	me := g.Seats[0]
	effectstest.D5681Spell(g, me, id, "Spark Fiend", "Creature — Beast", "", f020SparkFiend)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
}

func f020Notes(g *game.Game, id uuid.UUID) []string {
	var n []string
	g.ReadSnapshot(func() { n = g.NotesForEffect(id) })
	return n
}

func TestF020SparkFiendEntersAndSacrificesOnTwoThreeOrTwelve(t *testing.T) {
	for _, total := range []int{2, 3, 12} {
		id := uuid.New()
		g := f020Rolls(t, id, 2, f020Is(total))
		f020Fiend(t, g, id)
		if effectstest.FindBattlefieldCardForTest(g, id) != nil {
			t.Errorf("rolled %d: the Fiend should be sacrificed", total)
		}
	}
}

func TestF020SparkFiendStopsRollingOnSevenOrElevenAtEntry(t *testing.T) {
	for _, total := range []int{7, 11} {
		id := uuid.New()
		g := f020Rolls(t, id, 2, f020Is(total), f020Is(7))
		f020Fiend(t, g, id)
		if effectstest.FindBattlefieldCardForTest(g, id) == nil {
			t.Fatalf("rolled %d: the Fiend should stay", total)
		}
		// The next upkeep would roll a 7 and sacrifice it, but it rolls nothing.
		f020Upkeep(t, g, 0)
		f020Upkeep(t, g, 0)
		if effectstest.FindBattlefieldCardForTest(g, id) == nil {
			t.Errorf("entered with %d: the Fiend rolled again and was sacrificed", total)
		}
	}
}

func TestF020SparkFiendNotesTheTotalThenStopsOnTheNotedTotal(t *testing.T) {
	id := uuid.New()
	// Enters with 9 (noted), upkeep rolls a 4 (nothing), then a 9 (stop),
	// then nothing is rolled.
	g := f020Rolls(t, id, 2, f020Is(9), f020Is(4), f020Is(9), f020Is(7))
	f020Fiend(t, g, id)
	if notes := f020Notes(g, id); len(notes) != 1 || notes[0] != "spark-fiend-total:9" {
		t.Fatalf("notes %v, want the total 9 noted", notes)
	}
	f020Upkeep(t, g, 0)
	if effectstest.FindBattlefieldCardForTest(g, id) == nil || len(f020Notes(g, id)) != 1 {
		t.Fatalf("a 4 does nothing: %v", f020Notes(g, id))
	}
	f020Upkeep(t, g, 0)
	if notes := f020Notes(g, id); len(notes) != 2 || notes[1] != "spark-fiend-stop:1" {
		t.Fatalf("rolling the noted total should stop it: %v", notes)
	}
	f020Upkeep(t, g, 0)
	if effectstest.FindBattlefieldCardForTest(g, id) == nil {
		t.Error("it rolled (a 7) after it was told to stop")
	}
}

func TestF020SparkFiendIsSacrificedOnASevenAtUpkeep(t *testing.T) {
	id := uuid.New()
	g := f020Rolls(t, id, 2, f020Is(9), f020Is(7))
	f020Fiend(t, g, id)
	f020Upkeep(t, g, 0)
	if effectstest.FindBattlefieldCardForTest(g, id) != nil {
		t.Error("a 7 at upkeep should sacrifice the Fiend")
	}
	_ = strconv.Itoa
	_ = f020Not
}

// --- Mr. Monopoly, On the Go ---------------------------------------------

func f020Walker(g *game.Game, loyalty int) uuid.UUID {
	id := effectstest.PushCatalogPermanent(g, g.Seats[0].ID, "Mr. Monopoly, On the Go", "Legendary Planeswalker — Monopoly", f020Monopoly, false)
	g.WithWriteLock(func() { _ = g.AddCounterForEffect(id, game.CounterLoyalty, loyalty) })
	return id
}

func TestF020MrMonopolyZeroRollsLoyaltyCounters(t *testing.T) {
	id := uuid.New()
	g := f020Rolls(t, id, 1, f020Is(4))
	me := g.Seats[0]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	effectstest.PushCatalogPermanentWithID(g, id, me.ID, "Mr. Monopoly, On the Go", "Legendary Planeswalker — Monopoly", f020Monopoly, false)
	g.WithWriteLock(func() { _ = g.AddCounterForEffect(id, game.CounterLoyalty, 5) })
	if err := g.ActivateCatalogAbility(me.ID, id, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate the 0: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.FindBattlefieldCardForTest(g, id); c == nil || c.Counters[game.CounterLoyalty] != 9 {
		t.Errorf("loyalty %+v, want 5 + 4", c)
	}
}

func TestF020MrMonopolyShutDownDestroysAnArtifact(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	id := f020Walker(g, 5)
	rock := effectstest.B12Permanent(g, opp.ID, "Their Rock", "Artifact")
	if err := g.ActivateCatalogAbility(me.ID, id, 2, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: rock}}}); err != nil {
		t.Fatalf("activate the −4: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.FindBattlefieldCardForTest(g, rock) != nil {
		t.Error("the artifact survived")
	}
	if c := effectstest.FindBattlefieldCardForTest(g, id); c.Counters[game.CounterLoyalty] != 1 {
		t.Errorf("loyalty %d, want 5-4", c.Counters[game.CounterLoyalty])
	}
}

func TestF020MrMonopolyHeistExilesTwoOfTheirsToPlay(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	id := f020Walker(g, 5)
	lib := f020Library(g, opp, 1, 2, 3)
	if err := g.ActivateCatalogAbility(me.ID, id, 1, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}}); err != nil {
		t.Fatalf("activate the −2: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	got := f020Exiled(g, opp)
	if len(got) != 2 || !effectstest.HasID(got, lib[0]) || !effectstest.HasID(got, lib[1]) {
		t.Errorf("exiled %v, want the top two of their library", got)
	}
	if opp.Library.Size() != 1 {
		t.Errorf("their library %d, want 1", opp.Library.Size())
	}
}

func TestF020MrMonopolyPassGoMakesTwoHundredTreasures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	id := f020Walker(g, 40)
	if err := g.ActivateCatalogAbility(me.ID, id, 3, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate the −40: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountTreasuresControlledBy(g, me.ID); n != 200 {
		t.Errorf("%d Treasures, want 200", n)
	}
}

func TestF020MrMonopolyPassGoNeedsFortyLoyalty(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	id := f020Walker(g, 6)
	if err := g.ActivateCatalogAbility(me.ID, id, 3, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("the −40 was activated with 11 loyalty")
	}
}

// f020Library gives `p` a library of cards with the given mana values, the
// first of them on top.
func f020Library(g *game.Game, p *game.Player, values ...int) []uuid.UUID {
	var ids []uuid.UUID
	g.WithWriteLock(func() {
		p.Library = &game.Zone{Kind: game.ZoneLibrary, Owner: p.ID}
		for i := len(values) - 1; i >= 0; i-- {
			c := game.Card{InstanceID: uuid.New(), Name: "Card", TypeLine: "Sorcery", Owner: p.ID, Controller: p.ID}
			if values[i] > 0 {
				c.ManaCost = "{" + string(rune('0'+values[i])) + "}"
			}
			p.Library.PushTop(c)
		}
		for i := len(p.Library.Cards) - 1; i >= 0; i-- {
			ids = append(ids, p.Library.Cards[i].InstanceID)
		}
	})
	return ids
}

// f020Exiled is the cards in exile that `p` owns.
func f020Exiled(g *game.Game, p *game.Player) []uuid.UUID {
	var ids []uuid.UUID
	g.ReadSnapshot(func() {
		for _, c := range g.Exile.Cards {
			if c.Owner == p.ID {
				ids = append(ids, c.InstanceID)
			}
		}
	})
	return ids
}
