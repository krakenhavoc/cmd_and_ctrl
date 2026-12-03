package testsru

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f127_cards_test.go — S82 GAP7 batch f127 (#6479): the Alchemy
// cards built on seams S7-04 (perpetual changes) and S7-13 (conjure a
// duplicate).

const (
	f127SnarlfangOracle = "000d8291-d6a8-436e-9e17-7531333686a8"
	f127WoodlandOracle  = "556c82bf-eb33-4a51-8fe0-15b244ff16d3"
	f127KamiOracle      = "165c15b2-16be-4bb5-a2d8-a46eaf570579"
	f127GyoxOracle      = "e08a4569-eb90-4a95-9420-ebb8b8c0c906"
	f127IchorOracle     = "1b06a75f-a67b-4184-97e8-3a8d989639b8"
)

func TestF127EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f127SnarlfangOracle: "Snarlfang Vermin", f127WoodlandOracle: "Woodland Investigation",
		f127KamiOracle: "Kami of Transmutation", f127GyoxOracle: "Gyox, Brutal Carnivora",
		f127IchorOracle: "Ichor Aberration",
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

func f127Settle(t *testing.T, g *game.Game, me uuid.UUID) {
	t.Helper()
	for i := 0; i < 10; i++ {
		effectstest.AnswerOpenOrderingIfAny(t, g, me)
		effectstest.PassPriorityAroundTable(t, g)
		if len(g.PendingChoices) == 0 && g.Stack.Size() == 0 {
			return
		}
	}
}

func f127Card(g *game.Game, id uuid.UUID) game.Card {
	var c game.Card
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		c, _ = g.LookupCardForEffect(id)
	})
	return c
}

// --- Kami of Transmutation -----------------------------------------------

func TestF127KamiOfTransmutationMakesPermanentCardsInHandArtifactsOrEnchantments(t *testing.T) {
	for mode, want := range []string{"Artifact", "Enchantment"} {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me := g.Seats[g.Turn.ActiveSeat]
		bear, spell := uuid.New(), uuid.New()
		me.Hand.PushTop(game.Card{InstanceID: bear, Name: "Grizzly Bears", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
		me.Hand.PushTop(game.Card{InstanceID: spell, Name: "Shock", TypeLine: "Instant", Owner: me.ID, Controller: me.ID})
		kami := effectstest.PushCatalogPermanent(g, me.ID, "Kami of Transmutation", "Creature — Spirit", f127KamiOracle, false)
		g.WithWriteLock(func() { g.EmitEvent(game.Event{Kind: game.EventETB, CardID: kami}) })
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.ChooseModeNow(t, g, me.ID, []int{0, 1}, mode)
		f127Settle(t, g, me.ID)
		if c := f127Card(g, bear); !slices.Contains(c.Effective().Types, want) || !slices.Contains(c.Effective().Types, "Creature") {
			t.Errorf("mode %d: the creature card's types are %v, want Creature and %s", mode, c.Effective().Types, want)
		}
		if c := f127Card(g, spell); len(c.Perpetual) != 0 {
			t.Errorf("mode %d: the instant card changed (%d perpetual)", mode, len(c.Perpetual))
		}
	}
}

// --- Woodland Investigation ----------------------------------------------

func TestF127WoodlandInvestigationFetchesABasicThatBecomesAClue(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	ids := effectstest.SeedSearchLibrary(me,
		game.Card{Name: "Grizzly Bears", TypeLine: "Creature — Bear"},
		game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
	bears, forest := ids[0], ids[1]
	effectstest.CastCatalogSpell(t, g, "Woodland Investigation", "Sorcery", f127WoodlandOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerSearchNamed(t, g, me.ID, "Forest")
	f127Settle(t, g, me.ID)
	if !me.Hand.Contains(forest) {
		t.Fatal("the basic land was not put into my hand")
	}
	c := f127Card(g, forest)
	ch := c.Effective()
	if !slices.Contains(ch.Types, "Artifact") || !slices.Contains(ch.Types, "Land") || !slices.Contains(ch.Subtypes, "Clue") || !slices.Contains(ch.Subtypes, "Forest") {
		t.Errorf("the fetched land is %v — %v, want an artifact Clue land Forest", ch.Types, ch.Subtypes)
	}
	if me.Hand.Contains(bears) {
		t.Error("a non-land was fetched")
	}
}

// --- Ichor Aberration ----------------------------------------------------

func TestF127IchorAberrationGrowsOnProliferateFromTheBattlefield(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	ichor := effectstest.PushCatalogPermanent(g, me.ID, "Ichor Aberration", "Creature — Phyrexian Horror", f127IchorOracle, false)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == ichor {
				g.Battlefield.Cards[i].Power, g.Battlefield.Cards[i].Toughness = 3, 3
			}
		}
		g.EmitEvent(game.Event{Kind: game.EventProliferate, Actor: me.ID})
	})
	f127Settle(t, g, me.ID)
	if c := f127Card(g, ichor); c.CurrentPower() != 4 || c.CurrentToughness() != 4 {
		t.Errorf("Ichor Aberration is %d/%d after a proliferate, want 4/4", c.CurrentPower(), c.CurrentToughness())
	}
}

// From the graveyard it grows too, and may be cast from there this turn.
func TestF127IchorAberrationGrowsInTheGraveyardAndMayBeCast(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	ichor := effectstest.PushCatalogGraveyardCard(me, "Ichor Aberration", "Creature — Phyrexian Horror", f127IchorOracle, 3, 3)
	g.WithWriteLock(func() {
		for i := range me.Graveyard.Cards {
			if me.Graveyard.Cards[i].InstanceID == ichor {
				me.Graveyard.Cards[i].ManaCost = "{1}{U}{B}"
			}
		}
		g.EmitEvent(game.Event{Kind: game.EventProliferate, Actor: me.ID})
	})
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if g.Turn.Step != game.StepPrecombatMain || g.Stack.Size() != 0 {
		t.Fatalf("step %v, stack %d; want an empty stack in the main phase", g.Turn.Step, g.Stack.Size())
	}
	if c := f127Card(g, ichor); c.CurrentPower() != 4 || c.CurrentToughness() != 4 {
		t.Fatalf("Ichor Aberration is %d/%d in the graveyard after a proliferate, want 4/4", c.CurrentPower(), c.CurrentToughness())
	}
	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{U}{B}{B}"); err != nil {
		t.Fatalf("mana: %v", err)
	}
	if err := g.CastSpell(me.ID, ichor, game.CastSpellParams{FromZone: "graveyard"}); err != nil {
		t.Fatalf("cast it from the graveyard: %v", err)
	}
}

// --- Snarlfang Vermin ----------------------------------------------------

func TestF127SnarlfangVerminSuspectsWhatItDamagesAndPassesTheAbilityOn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	vermin := effectstest.PushCatalogPermanent(g, me.ID, "Snarlfang Vermin", "Creature — Rat", f127SnarlfangOracle, false)
	victim := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 4, 4)
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventDealDamage, Source: vermin, Target: victim, Amount: 2, Combat: true})
	})
	f127Settle(t, g, me.ID)
	c := f127Card(g, victim)
	if !c.Suspected {
		t.Fatal("the damaged creature was not suspected")
	}
	if n := len(c.Perpetual); n != 1 || c.Perpetual[0].Mod.Kind != game.ModGrantAbilities {
		t.Fatalf("the creature has %d perpetual changes, want the one ability grant", n)
	}
	// Damaged again: it is not given a second copy.
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventDealDamage, Source: vermin, Target: victim, Amount: 2, Combat: true})
	})
	f127Settle(t, g, me.ID)
	if n := len(f127Card(g, victim).Perpetual); n != 1 {
		t.Errorf("a second hit gave %d perpetual changes, want still 1", n)
	}
	// Damage to a player does not trigger it.
	other := effectstest.B12Creature(g, opp.ID, "Other Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventDealDamage, Source: vermin, Target: opp.ID, Amount: 2, Combat: true})
	})
	f127Settle(t, g, me.ID)
	if f127Card(g, other).Suspected {
		t.Error("an unrelated creature was suspected")
	}
}

func TestF127SnarlfangVerminInTheGraveyardDrainsWhenASuspectedCreatureDies(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.PushCatalogGraveyardCard(me, "Snarlfang Vermin", "Creature — Rat", f127SnarlfangOracle, 2, 1)
	suspect := effectstest.B12Creature(g, opp.ID, "Suspect", "Creature — Bear", 2, 2)
	plain := effectstest.B12Creature(g, opp.ID, "Plain", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() { g.SuspectForEffect(suspect) })
	before := opp.Life
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(plain); err != nil {
			t.Fatalf("destroy: %v", err)
		}
	})
	g.RunStateChecksForTest()
	f127Settle(t, g, me.ID)
	if opp.Life != before {
		t.Fatalf("an unsuspected creature dying cost the opponent %d life", before-opp.Life)
	}
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(suspect); err != nil {
			t.Fatalf("destroy: %v", err)
		}
	})
	g.RunStateChecksForTest()
	f127Settle(t, g, me.ID)
	if opp.Life != before-1 {
		t.Errorf("opponent life %d → %d, want 1 lost", before, opp.Life)
	}
}

// --- Gyox, Brutal Carnivora ----------------------------------------------

func TestF127GyoxConjuresOilCountersWorthOfDuplicatesAndShufflesThemIn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.PushCatalogPermanent(g, me.ID, "Gyox, Brutal Carnivora", "Legendary Creature — Phyrexian Warlock", f127GyoxOracle, false)
	bear := effectstest.B12Creature(g, me.ID, "Oiled Bear", "Creature — Bear", 2, 2)
	token := effectstest.B12Creature(g, me.ID, "Oiled Goblin", "Token Creature — Goblin", 1, 1)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			switch g.Battlefield.Cards[i].InstanceID {
			case bear, token:
				g.Battlefield.Cards[i].Counters = map[string]int{effects.OilCounter: 2}
			}
		}
	})
	before := me.Library.Size()
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(token); err != nil {
			t.Fatalf("destroy: %v", err)
		}
	})
	g.RunStateChecksForTest()
	f127Settle(t, g, me.ID)
	if me.Library.Size() != before {
		t.Fatal("a token with oil counters was duplicated")
	}
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(bear); err != nil {
			t.Fatalf("destroy: %v", err)
		}
	})
	g.RunStateChecksForTest()
	f127Settle(t, g, me.ID)
	var dups []game.Card
	for _, c := range me.Library.Cards {
		if c.Conjured && c.Name == "Oiled Bear" {
			dups = append(dups, c)
		}
	}
	if len(dups) != 2 || me.Library.Size() != before+2 {
		t.Fatalf("%d duplicates in my library (size %d → %d), want 2", len(dups), before, me.Library.Size())
	}
	for _, d := range dups {
		if c := f127Card(g, d.InstanceID); c.CurrentPower() != 4 || c.CurrentToughness() != 4 {
			t.Errorf("a duplicate is %d/%d, want 4/4 (2/2 +2/+2)", c.CurrentPower(), c.CurrentToughness())
		}
		if g.Exile.Contains(d.InstanceID) {
			t.Error("a duplicate is still in exile")
		}
	}
}
